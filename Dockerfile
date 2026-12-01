ARG GOLANG_VERSION=1.27
FROM golang:${GOLANG_VERSION}-trixie AS builder

ARG IMAGINARY_VERSION=dev
ARG LIBVIPS_VERSION=8.19.0

RUN DEBIAN_FRONTEND=noninteractive \
  apt-get update && \
  apt-get install --no-install-recommends -y \
  build-essential ca-certificates curl meson ninja-build pkg-config xz-utils \
  libexpat1-dev libglib2.0-dev libjpeg62-turbo-dev libspng-dev libwebp-dev \
  libcgif-dev libtiff-dev libexif-dev liblcms2-dev libheif-dev \
  libimagequant-dev liborc-0.4-dev libpango1.0-dev zlib1g-dev && \
  cd /tmp && \
  curl -fsSLO https://github.com/libvips/libvips/releases/download/v${LIBVIPS_VERSION}/vips-${LIBVIPS_VERSION}.tar.xz && \
  tar -xJf vips-${LIBVIPS_VERSION}.tar.xz && \
  cd /tmp/vips-${LIBVIPS_VERSION} && \
  meson setup build --prefix=/usr/local --libdir=lib \
    -Dbuildtype=release \
    -Ddeprecated=true \
    -Dexamples=false \
    -Dman=false \
    -Dpo=false \
    -Dtests=false \
    -Dtools=false \
    -Dcpp-docs=false \
    -Ddocs=false \
    -Dintrospection=disabled \
    -Dmodules=disabled \
    -Djpeg=enabled \
    -Dspng=enabled \
    -Dpng=disabled \
    -Dwebp=enabled \
    -Dcgif=enabled \
    -Dtiff=enabled \
    -Dexif=enabled \
    -Dlcms=enabled \
    -Dheif=enabled \
    -Dimagequant=enabled \
    -Dorc=enabled \
    -Dhighway=disabled \
    -Dpangocairo=enabled \
    -Drsvg=disabled \
    -Dpoppler=disabled \
    -Dpdfium=disabled \
    -Dmagick=disabled \
    -Dopenslide=disabled \
    -Dmatio=disabled \
    -Dcfitsio=disabled \
    -Dopenexr=disabled \
    -Dnifti=disabled \
    -Dopenjpeg=disabled \
    -Djpeg-xl=disabled \
    -Dfftw=disabled && \
  meson compile -C build && \
  meson install -C build && \
  ldconfig && \
  rm -rf /tmp/vips-${LIBVIPS_VERSION} /tmp/vips-${LIBVIPS_VERSION}.tar.xz /var/lib/apt/lists/*

RUN go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

WORKDIR /go/src/github.com/h2non/imaginary
ENV GO111MODULE=on PKG_CONFIG_PATH=/usr/local/lib/pkgconfig

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .

RUN go test -v -race -covermode=atomic . && golangci-lint run .

RUN go build -a \
    -o /go/bin/imaginary \
    -ldflags="-s -w -h -X main.Version=${IMAGINARY_VERSION}" \
    github.com/h2non/imaginary

FROM debian:trixie-slim

ARG IMAGINARY_VERSION

LABEL maintainer="tomas@aparicio.me" \
      org.label-schema.description="Fast, simple, scalable HTTP microservice for high-level image processing with first-class Docker support" \
      org.label-schema.schema-version="1.0" \
      org.label-schema.url="https://github.com/h2non/imaginary" \
      org.label-schema.vcs-url="https://github.com/h2non/imaginary" \
      org.label-schema.version="${IMAGINARY_VERSION}"

COPY --from=builder /usr/local/lib/libvips.so* /usr/local/lib/
COPY --from=builder /go/bin/imaginary /usr/local/bin/imaginary

RUN DEBIAN_FRONTEND=noninteractive \
  apt-get update && \
  apt-get install --no-install-recommends -y \
  ca-certificates libglib2.0-0t64 libjpeg62-turbo libspng0 \
  libwebp7 libwebpmux3 libwebpdemux2 libcgif0 libtiff6 libexif12 \
  liblcms2-2 libheif1 libheif-plugin-libde265 libheif-plugin-x265 \
  libimagequant0 liborc-0.4-0 libexpat1 \
  libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0 && \
  apt-get autoremove -y && \
  apt-get autoclean && \
  apt-get clean && \
  rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/* && \
  ldconfig

# Server port to listen
ENV PORT=9000

# Drop privileges for non-UID mapped environments
USER nobody

# Run the entrypoint command by default when the container starts.
ENTRYPOINT ["/usr/local/bin/imaginary"]

# Expose the server TCP port
EXPOSE ${PORT}
