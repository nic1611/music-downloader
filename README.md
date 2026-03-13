# 🎸 Music Downloader

Este projeto é um automatizador de downloads escrito em **Go** e executado via **Docker**. Ele processa uma lista de músicas, realiza a busca, baixa o áudio em alta qualidade e organiza tudo em uma pasta local com capas e metadados embutidos.

## 🚀 Funcionalidades

* **Download Automático:** Processa listas de arquivos `.txt`.
* **Alta Qualidade:** Converte vídeos para MP3 com bitrate variável (VBR 0).
* **Metadados Inteligentes:** Embuti automaticamente:
    * Capa do Álbum (Thumbnail).
    * Nome do Artista e Título.
    * Tags ID3 compatíveis com qualquer player.
* **Prevenção de Duplicatas:** Não baixa novamente arquivos que já existem na pasta.

## 🏗️ Arquitetura do Sistema

O projeto utiliza um container Docker para isolar as dependências de mídia, garantindo que você não precise instalar codecs no seu sistema operacional host.



---

## 📋 Pré-requisitos

* **Docker** instalado e rodando.
* **Docker Compose** instalado.

---

## 🛠️ Instalação e Uso

### 1. Preparação da Pasta (Apenas Linux/macOS)
Para evitar erros de permissão entre o container (Root) e o seu usuário, crie a pasta de saída e libere o acesso:
```bash
mkdir songs
chmod 777 songs
```

### 2. Execução
```bash
docker-compose up --build
```

### 3. Parar o Container
```bash
docker-compose down
``` 