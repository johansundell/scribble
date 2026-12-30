# Install sn on Windows

`sn` is the command-line client for Scribble. This guide installs it on 64-bit Windows 10 or 11. You don't need administrator rights.

You need:

- the address of your Scribble server, for example `https://notes.example.com`
- the authenticator app you use to log in to the Scribble web app

The screenshots show v4.0.34, a test user and a test server. Your version, folders and server address will differ.

## 1. Download

Open <https://github.com/johansundell/scribble/releases/latest>. Under **Assets**, click the file that ends in `windows_amd64.tar.gz`. Don't take the one that ends in `.sha512`.

![The release page, with scribble_v4.0.34_windows_amd64.tar.gz marked under Assets](images/install-sn-windows/download.png)

Your browser saves it in your **Downloads** folder. Leave it packed: the next step unpacks it.

## 2. Unpack

Open **PowerShell**: press the Windows key, type `powershell` and press Enter. Then paste this and press Enter:

```powershell
cd $env:USERPROFILE\Downloads
$dir = "$env:LOCALAPPDATA\Programs\sn"
mkdir $dir -Force | Out-Null
$file = Get-ChildItem scribble_*_windows_amd64.tar.gz | Sort-Object LastWriteTime | Select-Object -Last 1
tar.exe -xzf $file.Name -C $dir sn.exe
dir $dir
```

It takes the newest download and puts `sn.exe` in `AppData\Local\Programs\sn` in your user folder. The last line lists that folder, and `sn.exe` must be in it:

![PowerShell after the commands, listing sn.exe](images/install-sn-windows/unpack.png)

The archive also holds the desktop app (`scribble-gui.exe`) and the server (`scribble-server.exe`). `sn` needs neither.

## 3. Add sn to your PATH

The PATH is the list of folders where Windows looks for commands. With `sn` in it, you can type `sn` in any folder. In the same PowerShell window, paste:

```powershell
$dir = "$env:LOCALAPPDATA\Programs\sn"
$path = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($path -split ';') -notcontains $dir) { [Environment]::SetEnvironmentVariable('Path', "$dir;$path", 'User') }
```

**Close PowerShell and open it again.** Only new windows see the change.

## 4. Log in

Type this with your own server's address:

```powershell
sn login https://notes.example.com
```

Type the 6-digit code from your authenticator app and press Enter. Then check that it works:

```powershell
sn version
```

![sn login asks for the authenticator code, and sn version shows the client, the server and the login](images/install-sn-windows/login.png)

`sn` renews the login by itself. You only log in again if you haven't used `sn` for a year.

## 5. Use it

```powershell
sn new "Shopping list" "milk, eggs, bread"
sn append "Shopping list" "butter"
sn show "Shopping list"
sn ls
sn search milk
```

![Creating, extending, showing, listing and searching notes](images/install-sn-windows/use.png)

Put quotes around titles that have spaces.

| Command | What it does |
| --- | --- |
| `sn new "Title" "text"` | create a note |
| `sn append "Title" "text"` | add text at the end of a note; creates it if missing |
| `sn show "Title"` | print a note |
| `sn edit "Title"` | edit a note in Notepad; save and close Notepad to save the note |
| `sn ls` | list all notes |
| `sn search text` | find notes that contain the text |
| `sn rm "Title"` | delete a note; `sn undelete "Title"` brings it back |
| `sn help` | show every command |

The [`sn` README](../cmd/sn/README.md) describes them all.

### Send a command's output to a note

```powershell
ipconfig | sn appendcode "My network"
```

Windows PowerShell turns letters such as `å`, `ä` and `ö` into `?` when it sends text through `|`. To keep them, run this first in the same window:

```powershell
$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
```

Text you type as an argument, as in `sn append "Title" "smör"`, is not affected.

## Upgrade

`sn version` says `update available` when there is a newer release. Do steps [1](#1-download) and [2](#2-unpack) again. Your login and PATH stay as they are.

## Remove

```powershell
sn logout
$dir = "$env:LOCALAPPDATA\Programs\sn"
Remove-Item $dir -Recurse
$path = [Environment]::GetEnvironmentVariable('Path', 'User')
[Environment]::SetEnvironmentVariable('Path', (($path -split ';' | Where-Object { $_ -ne $dir }) -join ';'), 'User')
```

Your notes stay on the server.

## If something goes wrong

| You see | Do this |
| --- | --- |
| `sn` is not recognized | Close PowerShell and open it again. If that doesn't help, do step [3](#3-add-sn-to-your-path) again. |
| `tar.exe` cannot open the file, or nothing was unpacked | Check that the `windows_amd64.tar.gz` file is in **Downloads**. If your browser saved it elsewhere, move it there and do step [2](#2-unpack) again. |
| `that code is wrong or was already used` | Wait for the next code in the app and run `sn login` again. After 5 wrong codes, the server refuses you for 15 minutes. |
| `this version ... is too old for the server` | [Upgrade](#upgrade). |
| `not logged in: run sn login` | Do step [4](#4-log-in) again. |
