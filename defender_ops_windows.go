package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func runDefenderOperation(ctx context.Context, script string) (map[string]any, error) {
	root := os.Getenv("SystemRoot")
	if root == "" {
		return nil, fmt.Errorf("SystemRoot indisponível")
	}
	ps := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	command := "[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); $ErrorActionPreference='Stop'; $ProgressPreference='SilentlyContinue'; $result=& { " + script + " }; $result | ConvertTo-Json -Depth 8 -Compress"
	cmd := exec.CommandContext(ctx, ps, "-NoProfile", "-NonInteractive", "-Command", command)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	data, e := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("Consulta interrompida: %w. Uma varredura do Defender já solicitada pode continuar no Windows.", ctx.Err())
	}
	if e != nil {
		message := strings.TrimSpace(stderr.String())
		if len(message) > 1500 {
			message = message[:1500]
		}
		return nil, fmt.Errorf("Operação não confirmada: %v. %s", e, message)
	}
	var out map[string]any
	if e = json.Unmarshal(data, &out); e != nil || out == nil {
		return nil, fmt.Errorf("O Windows não retornou um relatório válido")
	}
	return out, nil
}