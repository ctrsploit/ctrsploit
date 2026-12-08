variable "APT_MIRROR" {
  default = "cdn-fastly.deb.debian.org"
}

variable "GOPROXY" {
  default = "https://goproxy.io,https://goproxy.cn,direct"
}

variable "SLIM_LDFLAGS" {
  default = "-s -w"
}

variable "APK_MIRROR" {
  default = ""
}

variable "TAG" {
  default = "latest"
}

group "default" {
  targets = ["binary"]
}

target "_common" {
  args = {
    APT_MIRROR = APT_MIRROR
    GOPROXY = GOPROXY
    SLIM_LDFLAGS = SLIM_LDFLAGS
  }
}

target "binary" {
  dockerfile = "Dockerfile_dev"
  inherits = ["_common"]
  target = "binary"
  output = ["bin"]
}

# Runtime image with ctrsploit built in.
#
# release-image       - host platform only; works with the default docker
#                       driver and loads into the local image store.
# release-image-multi - linux/amd64 + linux/arm64; needs a docker-container
#                       builder with qemu binfmt (e.g. CI), push with:
#                       docker buildx bake --push release-image-multi
target "_release-image" {
  dockerfile = "Dockerfile"
  inherits = ["_common"]
  args = {
    APK_MIRROR = APK_MIRROR
  }
  tags = [
    "ghcr.io/ctrsploit/ctrsploit:${TAG}",
    "ctrsploit:${TAG}",
  ]
}

target "release-image" {
  inherits = ["_release-image"]
}

target "release-image-multi" {
  inherits = ["_release-image"]
  platforms = ["linux/amd64", "linux/arm64"]
}
