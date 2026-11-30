# Using sn with the demo

`sn` is the command line client. #scribble

Download it from the [releases page](https://github.com/johansundell/scribble/releases), then log in to the demo with a code from the authenticator app you set up for the web app:

```bash
sn login https://demo1.sudde.net
```

`sn` saves the login in `~/.scribble` and renews it by itself. Then try:

```bash
sn ls
sn show "Welcome to the demo"
sn new "From the terminal" "Written with sn"
sn history "Work log"
sn diff "Work log"
sn backlinks "Pancakes"
sn deleted
sn undelete "Old todo"
sn autolink Ideas
```

For the desktop app (`scribble-gui`), open **File > Settings…** and enter the same URL and a code from the app. It keeps a copy of the notes. After the nightly reset it notices that the demo was replaced, loads the fresh notes, and sends edits it had not sent yet as new notes.

Back to [[Welcome to the demo]].
