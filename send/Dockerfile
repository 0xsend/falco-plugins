# libk8saudit.so from this branch, in an image that copies it into a Falco pod's plugin directory
# from an init container. Build from the repository root: docker build -f send/Dockerfile .
#
# Debian bookworm's glibc is older than the one in the Falco image, which loads the library.

FROM golang:1.26.10-bookworm@sha256:5de7c99eb78ca5e515a4c340235d0955ec5964a5071c492c15503d7c267da473 AS build
ENV GOTOOLCHAIN=local
WORKDIR /src
COPY . .
WORKDIR /src/plugins/k8saudit
RUN go mod download && go mod verify
RUN go vet ./... && go test -race -count=1 ./...
RUN make

FROM busybox:1.37-musl@sha256:ab3c17bffe320906cb217e1ef8d840a2c188a4a133b53216f6f10acb6360981d
COPY --from=build /src/plugins/k8saudit/libk8saudit.so /libk8saudit.so
COPY LICENSE /LICENSE
CMD ["cp", "/libk8saudit.so", "/usr/share/falco/plugins/libk8saudit.so"]
