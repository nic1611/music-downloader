FROM golang:1.21-bookworm

# Instalar dependências: nodejs (para o JS runtime), ffmpeg, etc.
RUN apt-get update && apt-get install -y \
    python3 python3-pip ffmpeg atomicparsley curl nodejs \
    && rm -rf /var/lib/apt/lists/*

# Instalar yt-dlp e mutagen
RUN curl -L https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp \
    && chmod a+rx /usr/local/bin/yt-dlp \
    && pip3 install --break-system-packages mutagen

WORKDIR /app
COPY main.go .
COPY musicas.txt .

RUN go mod init music-downloader && go mod tidy
RUN go build -o music-downloader main.go

CMD ["./music-downloader"]