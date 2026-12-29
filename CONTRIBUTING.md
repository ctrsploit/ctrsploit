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

### 2.2 Local targets

Use `make help` to list the targets available in your checkout. The
[build rules](./make/Makefile.build) define the current local targets.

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

### 2.4 Troubleshooting

`docker: 'buildx' is not a docker command.` when execute make binary

```
apt install docker-buildx-plugin
```

If it still doesn't work, try:
1. Reinstall Docker by following the [official docker documentation](https://docs.docker.com/engine/install/)
2. Check if there is a file at `~/.docker/cli-plugins/docker-buildx`, (if there is, remove it)

## 3. Progress of Development

See [vul/README.md](./vul/README.md) for the full vulnerability module status.
