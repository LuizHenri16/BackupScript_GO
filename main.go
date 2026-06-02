package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Falha ao carregar arquivo .env que define as variáveis: %v", err)
	}

	container := os.Getenv("DB_CONTAINER")
	dbname := os.Getenv("DB_NAME")
	dbuser := os.Getenv("DB_USER")
	dbpassword := os.Getenv("DB_PASSWORD")
	backupPath := os.Getenv("BACKUP_PATH")

	// cria o caminho do backup caso não exista
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		err := os.MkdirAll(backupPath, 0755)

		if err != nil {
			log.Fatalf("Falha ao criar caminho de backup: %v", err)
		}
	}

	// Comando para executar o pg_dump
	cmd := exec.Command("docker", "exec", "-e", "PGPASSWORD="+dbpassword, container, "pg_dump", "-U", dbuser, "-d", dbname)

	// Executar o comando
	output, err := cmd.Output()

	// Se houver um erro, vai parar e exibir o erro
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			log.Fatalf("Falha ao gerar backup: %s", exitErr.Stderr)
		}
		log.Fatalf("Falha ao gerar backup: %v", err)
	}

	// data do backup com formato definido
	now := time.Now().Format("2006-01-02_15-04-05")
	filename := filepath.Join(backupPath, "backup"+now+".sql")

	// cria o arquivo
	err = os.WriteFile(filename, output, 0644)
	if err != nil {
		log.Fatalf("Falha ao criar arquivo de backup: %v", err)
	}

	fmt.Printf("Backup criado com sucesso: %s\n", filename)

	cleanupBackups(backupPath, 7)

}

func cleanupBackups(backupPath string, maxBackups int) {
	files, err := os.ReadDir(backupPath)
	if err != nil {
		log.Printf("Falha ao ler o caminho de backup: %v", err)
		return
	}

	// cria uma lista de arquivos (apenas arquivos, sem diretórios)
	var backupFiles []os.FileInfo
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		info, err := file.Info()
		if err != nil {
			log.Printf("Falha ao obter informações do arquivo: %v", err)
			continue
		}
		backupFiles = append(backupFiles, info)
	}

	// ordena do mais recente para o mais antigo
	sort.Slice(backupFiles, func(i, j int) bool {
		return backupFiles[i].ModTime().After(backupFiles[j].ModTime())
	})

	// remove os arquivos além do limite de maxBackups
	for i, file := range backupFiles {
		if i < maxBackups {
			continue
		}
		filePath := filepath.Join(backupPath, file.Name())
		if err := os.Remove(filePath); err != nil {
			log.Printf("Falha ao remover arquivo de backup: %v", err)
			continue
		}
		fmt.Printf("Backup mais antigo removido com sucesso: %s\n", file.Name())
	}
}
