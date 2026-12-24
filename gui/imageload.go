package gui

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"github.com/johansundell/scribble/images"
	"golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

// Loading the images notes show (#278): from memory, the disk cache or the
// network, off the UI thread.

const (
	// imageLoads is how many images load at a time.
	imageLoads = 4
	// maxImagePixels caps an image's width times height, checked before it
	// is decoded.
	maxImagePixels = 50_000_000
	// maxImageWidth is how wide a decoded picture is kept, in pixels.
	maxImageWidth = 2560
	// imageMemoryLimit is how many bytes of decoded pictures are kept
	// besides the open note's.
	imageMemoryLimit = 100 << 20
)

// Swappable for testing.
var (
	// imageTimeout bounds downloading one image, not counting the wait for
	// its turn.
	imageTimeout = 30 * time.Second
	// imageDiskLimit is how many bytes of uploaded images are kept on disk.
	imageDiskLimit int64 = 500 << 20
	// imageCacheDir is where uploaded images are kept, shared between
	// servers: a file's name is the hash of its bytes.
	imageCacheDir = func() (string, error) {
		dir, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "scribble", "images"), nil
	}
	// onUI runs f on the UI thread.
	onUI = func(f func()) { fyne.Do(f) }
)

// imageSource is where an image comes from.
type imageSource struct {
	url *url.URL
	// file is an uploaded image's <sha256>.<ext>, "" for an image from
	// another site.
	file string
}

// newImageSource reads an image's destination in a note: an http(s) URL, or
// an uploaded image's path on the server at baseURL. It returns nil for any
// other.
func newImageSource(dest, baseURL string) *imageSource {
	dest = strings.TrimSpace(dest)
	if images.IsPath(dest) {
		u, err := url.Parse(baseURL + dest)
		if err != nil {
			return nil
		}
		return &imageSource{url: u, file: strings.TrimPrefix(dest, images.PathPrefix)}
	}
	u, err := url.Parse(dest)
	if err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return nil
	}
	return &imageSource{url: u}
}

// key names the image in the memory cache.
func (s *imageSource) key() string { return s.url.String() }

// picture is a decoded image.
type picture struct {
	image *image.RGBA
	size  fyne.Size // its natural size: one unit per pixel, as in a browser
}

// imageLoader loads images for the viewers.
type imageLoader struct {
	// http is not the API client's: it sends no login token.
	http   http.Client
	turns  chan struct{} // holds an element per image being loaded
	memory imageMemory
	disk   imageDisk
}

func newImageLoader() *imageLoader {
	l := &imageLoader{turns: make(chan struct{}, imageLoads)}
	if dir, err := imageCacheDir(); err == nil { // else nothing is kept
		l.disk.dir = dir
	}
	return l
}

// recent returns the picture of src if it is still in memory.
func (l *imageLoader) recent(src *imageSource) *picture { return l.memory.get(src.key()) }

// viewed notes that src was shown without loading it, so that the disk
// cache keeps it longer.
func (l *imageLoader) viewed(src *imageSource) {
	if src.file != "" {
		go l.disk.touch(src.file)
	}
}

// keep puts img, just uploaded, in the disk cache, to show it without a
// download.
func (l *imageLoader) keep(img images.Image) { l.disk.write(img.FileName(), img.Data) }

// load returns the picture of src, waiting for its turn. It blocks: call it
// off the UI thread.
func (l *imageLoader) load(ctx context.Context, src *imageSource) (*picture, error) {
	select {
	case l.turns <- struct{}{}:
		defer func() { <-l.turns }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err // both were ready
	}
	ctx, cancel := context.WithTimeout(ctx, imageTimeout)
	defer cancel()
	data, err := l.fetch(ctx, src)
	if err != nil {
		return nil, err
	}
	pic, err := decodePicture(data)
	if err != nil {
		return nil, err
	}
	l.memory.put(src.key(), pic)
	return pic, nil
}

// fetch returns the bytes of src. An uploaded image comes from the disk
// cache if it is there, and is put there if not.
func (l *imageLoader) fetch(ctx context.Context, src *imageSource) ([]byte, error) {
	if src.file == "" {
		return l.download(ctx, src.url)
	}
	if data, ok := l.disk.read(src.file); ok {
		return data, nil
	}
	data, err := l.download(ctx, src.url)
	if err != nil {
		return nil, err
	}
	if !hashMatches(src.file, data) {
		return nil, errors.New("the server sent something other than the image")
	}
	l.disk.write(src.file, data)
	return data, nil
}

func (l *imageLoader) download(ctx context.Context, u *url.URL) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := l.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}
	return readImage(resp.Body)
}

// readImage reads an image file, refusing one that is too large.
func readImage(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, images.MaxBytes+1))
	if err == nil && len(data) > images.MaxBytes {
		err = images.ErrTooLarge
	}
	return data, err
}

// hashMatches reports whether data is what file, <sha256>.<ext>, names.
func hashMatches(file string, data []byte) bool {
	id, _, ok := images.ParseFileName(file)
	return ok && images.IDOf(data) == id
}

// decodePicture decodes a PNG, JPEG, GIF (its first frame) or still WebP,
// scaling it down to maxImageWidth.
func decodePicture(data []byte) (pic *picture, err error) {
	defer func() {
		// The bytes come from anywhere, and a panic in a goroutine would
		// take the app down with any unsaved text.
		if r := recover(); r != nil {
			pic, err = nil, fmt.Errorf("image decoder: %v", r)
		}
	}()
	var config func(io.Reader) (image.Config, error)
	var decode func(io.Reader) (image.Image, error)
	switch http.DetectContentType(data) {
	case "image/png":
		config, decode = png.DecodeConfig, png.Decode
	case "image/jpeg":
		config, decode = jpeg.DecodeConfig, jpeg.Decode
	case "image/gif":
		config, decode = gif.DecodeConfig, gif.Decode
	case "image/webp":
		config, decode = webp.DecodeConfig, webp.Decode
	default:
		return nil, images.ErrUnsupported
	}
	c, err := config(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if c.Width <= 0 || c.Height <= 0 || int64(c.Width)*int64(c.Height) > maxImagePixels {
		return nil, errors.New("the image has too many pixels, or none")
	}
	img, err := decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return &picture{
		image: shrink(img, image.Rect(0, 0, c.Width, c.Height)),
		size:  fyne.NewSize(float32(c.Width), float32(c.Height)),
	}, nil
}

// shrink draws img, which covers all or (a GIF frame) part of full, as an
// RGBA picture no wider than maxImageWidth.
func shrink(img image.Image, full image.Rectangle) *image.RGBA {
	rgba, ok := img.(*image.RGBA)
	if !ok || img.Bounds() != full {
		rgba = image.NewRGBA(full)
		draw.Draw(rgba, img.Bounds(), img, img.Bounds().Min, draw.Src)
	}
	// ApproxBiLinear skips pixels when it scales to less than half, so go
	// there by halves. The better scalers need several times the memory.
	for w, h := full.Dx(), full.Dy(); w > maxImageWidth; {
		nw := max(w/2, maxImageWidth)
		nh := max(h*nw/w, 1)
		small := image.NewRGBA(image.Rect(0, 0, nw, nh))
		draw.ApproxBiLinear.Scale(small, small.Rect, rgba, rgba.Rect, draw.Src, nil)
		rgba, w, h = small, nw, nh
	}
	return rgba
}

// imageMemory keeps the pictures used last, up to imageMemoryLimit.
type imageMemory struct {
	mu    sync.Mutex
	kept  []keptPicture // least recently used first
	bytes int
}

type keptPicture struct {
	key string
	pic *picture
}

func (m *imageMemory) get(key string) *picture {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.index(key)
	if i < 0 {
		return nil
	}
	k := m.kept[i]
	m.kept = append(slices.Delete(m.kept, i, i+1), k)
	return k.pic
}

// put keeps pic, unless it would push out everything else and still not fit.
func (m *imageMemory) put(key string, pic *picture) {
	if len(pic.image.Pix) > imageMemoryLimit {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if i := m.index(key); i >= 0 {
		m.remove(i)
	}
	m.kept = append(m.kept, keptPicture{key, pic})
	m.bytes += len(pic.image.Pix)
	for m.bytes > imageMemoryLimit {
		m.remove(0)
	}
}

func (m *imageMemory) index(key string) int {
	return slices.IndexFunc(m.kept, func(k keptPicture) bool { return k.key == key })
}

func (m *imageMemory) remove(i int) {
	m.bytes -= len(m.kept[i].pic.image.Pix)
	m.kept = slices.Delete(m.kept, i, i+1)
}

// imageDisk keeps uploaded images in dir, up to imageDiskLimit. A file's
// modification time is when it was last viewed. Trouble with the disk is
// not reported: it only means downloading the image again.
type imageDisk struct {
	dir string     // "" keeps nothing
	mu  sync.Mutex // held while pruning
}

// read returns the image in file, if it is there and undamaged.
func (d *imageDisk) read(file string) ([]byte, bool) {
	if d.dir == "" {
		return nil, false
	}
	f, err := os.Open(filepath.Join(d.dir, file))
	if err != nil {
		return nil, false
	}
	data, err := readImage(f)
	f.Close()
	if err != nil || !hashMatches(file, data) {
		return nil, false // write replaces it
	}
	d.touch(file)
	return data, true
}

// touch marks file as viewed now.
func (d *imageDisk) touch(file string) {
	if d.dir != "" {
		now := time.Now()
		_ = os.Chtimes(filepath.Join(d.dir, file), now, now)
	}
}

// write keeps data in file. It is moved into place whole, since another
// scribble-gui may be reading it.
func (d *imageDisk) write(file string, data []byte) {
	if d.dir == "" || os.MkdirAll(d.dir, 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(d.dir, "download-*")
	if err != nil {
		return
	}
	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Close()); err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(d.dir, file))
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return
	}
	d.prune()
}

// prune deletes the least recently viewed files until the rest fit.
func (d *imageDisk) prune() {
	d.mu.Lock()
	defer d.mu.Unlock()
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		return
	}
	var files []os.FileInfo
	total := int64(0)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			files = append(files, info)
			total += info.Size()
		}
	}
	slices.SortFunc(files, func(a, b os.FileInfo) int {
		return cmp.Or(a.ModTime().Compare(b.ModTime()), strings.Compare(a.Name(), b.Name()))
	})
	for _, f := range files {
		if total <= imageDiskLimit {
			return
		}
		if os.Remove(filepath.Join(d.dir, f.Name())) == nil {
			total -= f.Size()
		}
	}
}
