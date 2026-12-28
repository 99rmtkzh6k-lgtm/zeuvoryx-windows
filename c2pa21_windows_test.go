//go:build windows && labc2pa21

package main

import (
    "crypto/sha256"
    "encoding/base64"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// The unsigned, synthetic MP4 is the exact source from historical LAB run 52208757987.
// This item does not sign it or run the positive test.
const c2pa21Unsigned = "AAAAIGZ0eXBpc29tAAACAGlzb21pc28yYXZjMW1wNDEAAAAIZnJlZQAAAvNtZGF0AAACrQYF//+p3EXpvebZSLeWLNgg2SPu73gyNjQgLSBjb3JlIDE2NCByMzEwOCAzMWUxOWY5IC0gSC4yNjQvTVBFRy00IEFWQyBjb2RlYyAtIENvcHlsZWZ0IDIwMDMtMjAyMyAtIGh0dHA6Ly93d3cudmlkZW9sYW4ub3JnL3gyNjQuaHRtbCAtIG9wdGlvbnM6IGNhYmFjPTEgcmVmPTMgZGVibG9jaz0xOjA6MCBhbmFseXNlPTB4MzoweDExMyBtZT1oZXggc3VibWU9NyBwc3k9MSBwc3lfcmQ9MS4wMDowLjAwIG1peGVkX3JlZj0xIG1lX3JhbmdlPTE2IGNocm9tYV9tZT0xIHRyZWxsaXM9MSA4eDhkY3Q9MSBjcW09MCBkZWFkem9uZT0yMSwxMSBmYXN0X3Bza2lwPTEgY2hyb21hX3FwX29mZnNldD0tMiB0aHJlYWRzPTEgbG9va2FoZWFkX3RocmVhZHM9MSBzbGljZWRfdGhyZWFkcz0wIG5yPTAgZGVjaW1hdGU9MSBpbnRlcmxhY2VkPTAgYmx1cmF5X2NvbXBhdD0wIGNvbnN0cmFpbmVkX2ludHJhPTAgYmZyYW1lcz0zIGJfcHlyYW1pZD0yIGJfYWRhcHQ9MSBiX2JpYXM9MCBkaXJlY3Q9MSB3ZWlnaHRiPTEgb3Blbl9nb3A9MCB3ZWlnaHRwPTIga2V5aW50PTI1MCBrZXlpbnRfbWluPTIgc2NlbmVjdXQ9NDAgaW50cmFfcmVmcmVzaD0wIHJjX2xvb2thaGVhZD00MCByYz1jcmYgbWJ0cmVlPTEgY3JmPTIzLjAgcWNvbXA9MC42MCBxcG1pbj0wIHFwbWF4PTY5IHFwc3RlcD00IGlwX3JhdGlvPTEuNDAgYXE9MToxLjAwAIAAAAAoZYiEABT//uzafgU3DFb59dMhveAAtyupp6YlYATtmCGq4lArFCfPfwAAAApBmiFsQS/+tSvvAAADMW1vb3YAAABsbXZoZAAAAAAAAAAAAAAAAAAAA+gAAAPoAAEAAAEAAAAAAAAAAAAAAAABAAAAAAAAAAAAAAAAAAAAAQAAAAAAAAAAAAAAAAAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAJcdHJhawAAAFx0a2hkAAAAAwAAAAAAAAAAAAAAAQAAAAAAAAPoAAAAAAAAAAAAAAAAAAAAAAABAAAAAAAAAAAAAAAAAAAAAQAAAAAAAAAAAAAAAAAAQAAAAABAAAAAQAAAAAAAJGVkdHMAAAAcZWxzdAAAAAAAAAABAAAD6AAAAAAAAQAAAAAB1G1kaWEAAAAgbWRoZAAAAAAAAAAAAAAAAAAAQAAAAEAAVcQAAAAAAC1oZGxyAAAAAAAAAAB2aWRlAAAAAAAAAAAAAAAAVmlkZW9IYW5kbGVyAAAAAX9taW5mAAAAFHZtaGQAAAABAAAAAAAAAAAAAAAkZGluZgAAABxkcmVmAAAAAAAAAAEAAAAMdXJsIAAAAAEAAAE/c3RibAAAAL9zdHNkAAAAAAAAAAEAAACvYXZjMQAAAAAAAAABAAAAAAAAAAAAAAAAAAAAAABAAEAASAAAAEgAAAAAAAAAARVMYXZjNjEuMTkuMTAxIGxpYngyNjQAAAAAAAAAAAAAABj//wAAADVhdmNDAWQACv/hABhnZAAKrNlEJsBEAAADAAQAAAMAEDxIllgBAAZo6+PLIsD9+PgAAAAAEHBhc3AAAAABAAAAAQAAABRidHJ0AAAAAAAAF1gAAAAAAAAAGHN0dHMAAAAAAAAAAQAAAAIAACAAAAAAFHN0c3MAAAAAAAAAAQAAAAEAAAAcc3RzYwAAAAAAAAABAAAAAQAAAAIAAAABAAAAHHN0c3oAAAAAAAAAAAAAAAIAAALdAAAADgAAABRzdGNvAAAAAAAAAAEAAAAwAAAAYXVkdGEAAABZbWV0YQAAAAAAAAAhaGRscgAAAAAAAAAAbWRpcmFwcGwAAAAAAAAAAAAAAAAsaWxzdAAAACSpdG9vAAAAHGRhdGEAAAABAAAAAExhdmY2MS43LjEwMw=="

func TestC2PA21Negative(t *testing.T) {
    self, err := os.Executable()
    if err != nil { t.Fatal(err) }
    tool := filepath.Join(filepath.Dir(self), "media-verifier", "c2patool.exe")
    original, err := os.ReadFile(tool)
    if err != nil { t.Fatal(err) }
    const toolPin = "53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1"
    if len(original) != 29233152 || fmt.Sprintf("%x", sha256.Sum256(original)) != toolPin { t.Fatal("unexpected adjacent helper") }
    t.Cleanup(func() {
        after, err := os.ReadFile(tool)
        if err != nil || fmt.Sprintf("%x", sha256.Sum256(after)) != toolPin { t.Fatal("helper identity changed", err) }
    })
    data, err := base64.StdEncoding.DecodeString(c2pa21Unsigned)
    if err != nil { t.Fatal(err) }
    if fmt.Sprintf("%x", sha256.Sum256(data)) != "9d206b4a904043454a7a40e6444a734965f3eb69a3fc0fc190aed8e60009d8dd" { t.Fatal("unsigned fixture identity differs") }
    t.Run("Unsigned", func(t *testing.T) {
        p := filepath.Join(t.TempDir(), "unsigned.mp4")
        if err := os.WriteFile(p, data, 0600); err != nil { t.Fatal(err) }
        r, err := verifyVideo(p)
        if err != nil { t.Fatal(err) }
        t.Logf("status=%v details=%v", r["status"], r["details"])
        if r["status"] != "inconclusivo: nenhuma credencial encontrada" ||
            r["details"] != "A ausência de credenciais não comprova que o vídeo é real ou gerado por IA." {
            t.Fatalf("unsigned synthetic video misclassified: %v", r)
        }
        after, err := os.ReadFile(p)
        if err != nil || sha256.Sum256(after) != sha256.Sum256(data) { t.Fatal("input changed", err) }
    })
    t.Run("Malformed", func(t *testing.T) {
        p := filepath.Join(t.TempDir(), "malformed.mp4")
        if err := os.WriteFile(p, []byte("invalid mp4 fixture"), 0600); err != nil { t.Fatal(err) }
        r, err := verifyVideo(p)
        if err != nil { t.Fatal(err) }
        t.Logf("status=%v details=%v", r["status"], r["details"])
        if r["status"] != "inconclusivo: falha ou formato sem suporte" { t.Fatalf("malformed input misclassified: %v", r) }
    })
    t.Run("UnsupportedExtension", func(t *testing.T) {
        p := filepath.Join(t.TempDir(), "unsigned.txt")
        if err := os.WriteFile(p, data, 0600); err != nil { t.Fatal(err) }
        r, err := verifyVideo(p)
        if err == nil || r != nil || !strings.Contains(err.Error(),"MP4 ou MOV") { t.Fatalf("unsupported extension accepted: %v %v", r, err) }
        t.Log(err)
    })
}
