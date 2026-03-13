package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Nome da pasta onde as músicas serão salvas
	outputFolder := "songs"
	inputFile := "musicas.txt"

	// 1. Criar a pasta se ela não existir
	err := os.MkdirAll(outputFolder, os.ModePerm)
	if err != nil {
		fmt.Printf("Erro ao criar a pasta: %v\n", err)
		return
	}

	// 2. Abrir o arquivo com a lista
	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Printf("Erro: Certifique-se de que o arquivo '%s' existe.\n", inputFile)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	fmt.Printf("📁 As músicas serão salvas em: %s\n", outputFolder)
	fmt.Println("🚀 Iniciando downloads...")

	for scanner.Scan() {
		musica := strings.TrimSpace(scanner.Text())
		if musica == "" {
			continue
		}

		fmt.Printf("\n🎵 Buscando: %s\n", musica)

		// 3. Configurar o caminho de saída (Folder/NomeDaMusica.mp3)
		outputPath := filepath.Join(outputFolder, "%(title)s.%(ext)s")

		// Argumentos do yt-dlp
		args := []string{
			"ytsearch1:" + musica,
			"--extract-audio",
			"--audio-format", "mp3",
			"--audio-quality", "0",
			"--output", outputPath, // Define o destino na pasta criada
			"--no-playlist",     // Garante que não baixe playlists inteiras por engano
			"--embed-thumbnail", // Baixa a capa do vídeo e coloca no MP3
			"--embed-metadata",  // Coloca título, artista e data nas tags ID3
			"--add-metadata",    // Garante a compatibilidade extra de tags
		}

		cmd := exec.Command("yt-dlp", args...)

		// Opcional: Mostrar o progresso do yt-dlp no terminal
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err := cmd.Run()
		if err != nil {
			fmt.Printf("❌ Erro ao processar '%s': %v\n", musica, err)
		} else {
			fmt.Printf("✅ Sucesso: %s\n", musica)
		}
	}

	fmt.Println("\n🏁 Tudo pronto! Verifique a pasta:", outputFolder)
}
