#!/usr/bin/env bash
# Rebuilds the web editor's copy of CodeMirror (#301): one file in
# assets/js/vendor/codemirror/, named by its hash because browsers keep it
# for a week, and the import in assets/js/live.js. Only updating CodeMirror
# needs this, and npm: the file is committed, so a build of Scribble doesn't.
#
# Usage: build-codemirror.sh
set -euo pipefail

VERSIONS=(
	@codemirror/state@6.7.6
	@codemirror/view@6.44.5
	@codemirror/commands@6.11.2
	@codemirror/language@6.13.1
	@codemirror/lang-markdown@6.5.3
)
ESBUILD=esbuild@0.28.2

root=$(cd "$(dirname "$0")/.." && pwd)
out="$root/assets/js/vendor/codemirror"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"

cat >entry.js <<'JS'
export { EditorState, Annotation } from "@codemirror/state";
export { EditorView, ViewPlugin, Decoration, WidgetType, keymap, drawSelection } from "@codemirror/view";
export { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
export { markdown, markdownLanguage } from "@codemirror/lang-markdown";
export { syntaxTree } from "@codemirror/language";
JS
npm init -y >/dev/null
npm install --silent --ignore-scripts "${VERSIONS[@]}"
# esbuild's own install script fetches its binary.
npm install --silent "$ESBUILD"
npx esbuild entry.js --bundle --minify --format=esm --legal-comments=none --log-level=warning --outfile=bundle.js

{
	echo "// CodeMirror 6, MIT (see LICENSE), bundled by scripts/build-codemirror.sh from"
	echo "// ${VERSIONS[*]}"
	echo "// and the packages they need. https://codemirror.net/"
	cat bundle.js
} >codemirror.js
name="codemirror-$(sha256sum codemirror.js | cut -c1-12).js"

mkdir -p "$out"
rm -f "$out"/codemirror-*.js
cp codemirror.js "$out/$name"
cp node_modules/@codemirror/view/LICENSE "$out/LICENSE"
sed -i "s#vendor/codemirror/codemirror-[^\"]*\.js#vendor/codemirror/$name#" "$root/assets/js/live.js"
echo "$name"
