package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func main() {
	codePayload := "while True:\n\tpass"

	fmt.Println("Creating temp directory...")
	tempDir, err := os.MkdirTemp("", "runner_*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tempDir)
	fmt.Printf("Created temp directory: %s\n", tempDir)

	filePath := filepath.Join(tempDir, "main.py")
	f, err := os.Create(filePath)
	if err != nil {
		log.Fatal(err)
	}

	_, err = f.WriteString(codePayload)
	if err != nil {
		log.Fatal(err)
	}

	f.Close()

	fmt.Println("Starting execution with 2-second timeout...")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "python3", filePath)

	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Printf("Execution Error/Timeout: %v\n", err)
	}

	fmt.Printf("Process Output:\n%s\n", string(output))
	fmt.Println("Sandbox finished. Temp directory deleted.")
}
