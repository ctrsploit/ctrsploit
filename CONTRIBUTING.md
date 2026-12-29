# HOW TO CONTRIBUTE

## 1. Git
### 1.1 fork a repository
Fork the github.com/ctrsploit/ctrsploit

### 1.2 clone the repository you forked
eg.
```
git clone git@github.com:ssst0n3/ctrsploit.git
```

### 1.3 commit and push your code
```
echo "dry run by ssst0n3" >> push.txt
git add .
git commit -m "ssst0n3's dryrun"
git push
```

### 1.4 pull request
Click the button 'Compare & pull request'

## 2. Build

### 2.1 Build in Container

```bash
make binary && ls -lah bin/release
```

### 2.2 Build in Local

```bash
make build-ctrsploit
```

### 2.3 Mirror

```bash
export APT_MIRROR=<your apt mirror>
export GOPROXY=https://goproxy.io,https://goproxy.cn,direct
make binary
```

or 

```bash
make binary CN=1
```

### 2.3 troubleshooting

`docker: 'buildx' is not a docker command.` when execute make binary

```
apt install docker-buildx-plugin
```

If it still doesn't work, try:
1. Reinstall Docker by following the [official docker documentation](https://docs.docker.com/engine/install/)
2. Check if there is a file at `~/.docker/cli-plugins/docker-buildx`, (if there is, remove it)

## Rendering terminal recordings

With Python 3 and [svg-term-cli](https://github.com/marionebl/svg-term-cli)
on your PATH, convert a reviewed [asciicast v2](https://docs.asciinema.org/manual/asciicast/v2/)
recording from the repository root.

```sh
python3 script/cast_to_svg.py demo.cast video.svg
```

Record at a fixed terminal size. The converter passes only the initial
dimensions and timed output to the local renderer. Output can still contain
echoed input, hostnames or credentials. Check the recording before rendering
and review the SVG before committing it.

Conversion failures leave an existing SVG intact. Run
`python3 -m unittest script.test_cast_to_svg` to test the converter.

## 3. Progress of Development

See [vul/README.md](./vul/README.md) for the full vulnerability module status.
