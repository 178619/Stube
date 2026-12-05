## Live Instance

You can try Stube on [stube.floatick.com](https://stube.floatick.com).

# Stube

Stube is a golang project to build a lightweight, self-hosted media streaming server. It is a fork of the original repository [tube](https://github.com/wybiral/tube).

This project is rather for myself but you are free to use it (if you ever wanted to). I was looking for a way to host some video files in my local network without having to install annoying stuff on either side of servers and clients, and I found this simple and good enough. Since I am a beginner in programming I'm also using this as my playground to mess with GitHub and some basic codes.

Some of the key features include:
- Easy to add videos (just move a file into the folder)
- No database (video info pulled from file metadata)
- No JavaScript required (the base player UI is entirely HTML)
- Easy to customize CSS and HTML template
- Automatically generates RSS feed (at `/feed.xml`)
- Builtin Tor onion service support

By default the server is configured to run on 127.0.0.1:0 which will assign a random port every time you run it. This is to avoid conflicting with other applications and to ensure privacy. You can configure this to be any specific host:port by editing `config.json` or with `-H` / `-p` flags. On first run, `config.json` is generated with default values if it doesn't exist. Use `./tube -C` to generate/validate it without starting the server. You can also change the RSS feed details and library path from `config.json`.

---

The biggest difference between the original project and this one is the video controls based on JavaScript. Although being JS-Free is great for both security and privacy, it makes controls rely on browser native controller which usually doesn't really provide a good user experience. Also it becomes pointless when you want to use it for a local video streaming server rather than for a public channel.

Still, it will not use any third-party script or CDN, to maintain an isolated environment so it can prevent any leakage of personal data. You also can still play videos without JavaScript. Turning off JavaScript will make you able to use browser native controls.

While Stube currently is just a fork repository that adds barely more than some Javascripts, its ultimate goal is to create a complete personal media streaming server while being lightweight, portable and simple enough. You will be able to access all the media files you own in your Stube (in a million years).

Supported File Formats:
- Video
    - MP4*
    - OGG (OGV)
- Audio 
    - MP3
    - FLAC
    - WAV
    - OGG (OGA)
- Playable Files (Metadata are ignored)
    - WEBA
    - WEBM
- Captions / Subtitles
    - VTT

Note that tube (and Stube) relies on clients' media processing capabilities. If the codec is not available for the client, it simply won't play.

Also, some formats not in the list might play just fine on some browsers if they do support it; e.g. MKV files can be played with Blink on numerous systems, while Intel/M1/M2 Safari cannot play AV1 MP4 files.

Since all of the media info comes from metadata it's also useful to have a metadata editor such as [EasyTAG](https://github.com/GNOME/easytag) (which supports attaching images as thumbnails too).

All differences from the original work:
- Has a video controller based on Javascript, for both pointers and keyboards. Enabled when Javascript is on.
- Loads Files in Subfolders.
- Basic Search Function.
- Video-only Page for Embeds (iframes).
- Loads WebVTT Files.

To use VTT files, they have to be in the same folder with the video, and have the filename in the appropriate format.
```
- videos
    - video1.mp4        - Video File
    - video1.webm       - Video File
    - video1.en.vtt     - VTT File, works for both files
    - video1.mp4.en.vtt - VTT File, works for video1.mp4 file
```

Todo:
- Home (/) with a sitemap and a better searching
- Books (/b/) ePub/PDF
- Games (/g/) Browser Based Games
- Images (/i/) png/jpeg/gif/webp
- Comics (/c/) Listed Images
- Series (/s/) Listed Videos/Audios

# Installation

## Flags
```
  -c, --config string   Path to the config file (default "config.json")
  -H, --host string     Hostname / IP
  -p, --port int        Port number
  -C, --validate        Validate config file (Create if not exist) then exit
  -h, --help            Help message
```

## From release

1. Download [release](https://github.com/178619/Stube/releases) for your platform
2. Extract zip archive
3. Run `tube` executable to start server (this will output the URL for accessing from a browser)
4. Move videos to `videos` directory
5. Open the URL from step 3 and enjoy!

## From source

1. [Install Golang](https://golang.org/doc/install) if you don't already have it
2. `git clone https://github.com/178619/Stube.git`
3. `cd Stube`
4. `go run main.go` (this will output the URL for accessing from a browser)
5. Move videos to `./videos` directory
6. Open the URL from step 4 and enjoy!
