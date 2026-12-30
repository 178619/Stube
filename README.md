## Live Instance
You can try Stube on [stube.floatick.com](https://stube.floatick.com).

# Stube
Stube is a golang project to build a lightweight, self-hosted media streaming server. It is a fork of the original repository [tube](https://github.com/wybiral/tube).

This project is mainly for myself but you are free to use it (if you ever wanted to). I was looking for a way to host some video files in my local network without having to install annoying stuff on either side of servers and clients, and I found this simple and good enough. Since I am a beginner in programming I'm also using this as my playground to mess with GitHub and some basic code.

Some of the key features include:
- Easy to add media files (just move a file into the folder)
- No database (media info pulled from file metadata)
- No JavaScript required (the base player UI is entirely HTML)
- Easy to customize CSS and HTML template
- Automatically generates RSS feed (at `/feed.xml`)
- Builtin Tor onion service support

Since all of the media info comes from metadata it's also useful to have a metadata editor such as [EasyTAG](https://github.com/GNOME/easytag) (which supports attaching images as thumbnails too).

By default the server is configured to run on 127.0.0.1:0 which will assign a random port every time you run it. This is to avoid conflicting with other applications and to ensure privacy. You can configure this to be any specific host:port by editing `config.json` or with `-H` / `-p` flags. On first run, `config.json` is generated with default values if it doesn't exist. Use `./tube -C` to generate/validate it without starting the server. You can also change the RSS feed details and library path from `config.json`.

---

There's a major difference between the original project and this one that it introduces optional JavaScript-based controls. Although being JS-Free is great for both security and privacy, it makes controls rely on browser native controls which usually doesn't really provide a good user experience. Also it becomes pointless when you want to use it for a local video streaming server rather than for a public channel.

Still, it will not use any third-party script or CDN, to maintain an isolated environment so it can prevent any leakage of personal data. You also can still play videos without JavaScript. Turning off JavaScript will allow you to use browser native controls.

Stube's ultimate goal is to create a complete personal media streaming server while being lightweight, portable and simple enough. You will be able to access all the media files you own in your Stube (in a million years).

## Supported Files
### Audio / Video
MP4 files were the original targets of the project and expected to work. Other video file formats, such as WebM, OGV, MKV, MOV, AVI etc. may or may not work depending on the clients.

Common audio formats such as MP3, FLAC, OGG/OPUS and WAV are expected to work.

In any case, the client has to support the file's codec.

### Caption
Stube only supports VTT files for captions.

To use VTT files, they have to be in the same path as the video, and have the filename in the appropriate format.
```
- videos
    - video1.mp4        - Video File
    - video1.webm       - Video File
    - video1.en.vtt     - VTT File, works for both files
    - video1.mp4.en.vtt - VTT File, works for video1.mp4 file
```

The captions do not have to be in the same physical directory as long as they share the virtual path. For example, you can set the same prefix for two directories where one has videos and the other has captions to add captions.
```
"library": [
  { "path": "videos", "prefix": "v" },
  { "path": "captions", "prefix": "v" }
]
```

### Book
Stube supports ePub 2/3 format e-Book files.

### Image
Stube has a simple image viewer that loads all image files from a single path.

You can use this as a basic comics reader as well. (Updates are planned to enhance this)

### Document
You can read PDF files and text files from Stube. (In fact this is simply an inline file viewer that all browsers happen to have)

### Others
You can download any file from the server as long as it is in the library defined in the configuration file.

In addition, you can directly access files in ZIP archives, although you cannot use Stube's player for these files.

## Installation

### From release

1. Download [release](https://github.com/178619/Stube/releases) for your platform
2. Extract the archive
3. Run `tube` executable to start server (this will output the URL for accessing from a browser)
4. Move files to `videos` directory
5. Open the URL from step 3 and enjoy!

### From source

1. [Install Golang](https://golang.org/doc/install) if you don't already have it
2. `git clone https://github.com/178619/Stube.git`
3. `cd Stube`
4. `go run main.go` (this will output the URL for accessing from a browser)
5. Move files to `videos` directory
6. Open the URL from step 4 and enjoy!

### Flags
```
  -c, --config string   Path to the config file (default "config.json")
  -P, --path string     Path to the library (Overrides config)
  -H, --host string     Hostname / IP (Overrides config)
  -p, --port int        Port number (Overrides config)
  -C, --validate        Validate config file (Create if not exist) then exit
  -v, --version         Print version
  -h, --help            Print help message
```