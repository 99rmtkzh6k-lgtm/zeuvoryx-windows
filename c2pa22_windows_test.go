//go:build windows && labc2pa22

package main

import (
    "context"
    "crypto/sha256"
    "encoding/base64"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
    "time"
)

// Exact unsigned synthetic LAB source from historical run 52208757987.
const c2pa22Source = "AAAAIGZ0eXBpc29tAAACAGlzb21pc28yYXZjMW1wNDEAAAAIZnJlZQAAAvNtZGF0AAACrQYF//+p3EXpvebZSLeWLNgg2SPu73gyNjQgLSBjb3JlIDE2NCByMzEwOCAzMWUxOWY5IC0gSC4yNjQvTVBFRy00IEFWQyBjb2RlYyAtIENvcHlsZWZ0IDIwMDMtMjAyMyAtIGh0dHA6Ly93d3cudmlkZW9sYW4ub3JnL3gyNjQuaHRtbCAtIG9wdGlvbnM6IGNhYmFjPTEgcmVmPTMgZGVibG9jaz0xOjA6MCBhbmFseXNlPTB4MzoweDExMyBtZT1oZXggc3VibWU9NyBwc3k9MSBwc3lfcmQ9MS4wMDowLjAwIG1peGVkX3JlZj0xIG1lX3JhbmdlPTE2IGNocm9tYV9tZT0xIHRyZWxsaXM9MSA4eDhkY3Q9MSBjcW09MCBkZWFkem9uZT0yMSwxMSBmYXN0X3Bza2lwPTEgY2hyb21hX3FwX29mZnNldD0tMiB0aHJlYWRzPTEgbG9va2FoZWFkX3RocmVhZHM9MSBzbGljZWRfdGhyZWFkcz0wIG5yPTAgZGVjaW1hdGU9MSBpbnRlcmxhY2VkPTAgYmx1cmF5X2NvbXBhdD0wIGNvbnN0cmFpbmVkX2ludHJhPTAgYmZyYW1lcz0zIGJfcHlyYW1pZD0yIGJfYWRhcHQ9MSBiX2JpYXM9MCBkaXJlY3Q9MSB3ZWlnaHRiPTEgb3Blbl9nb3A9MCB3ZWlnaHRwPTIga2V5aW50PTI1MCBrZXlpbnRfbWluPTIgc2NlbmVjdXQ9NDAgaW50cmFfcmVmcmVzaD0wIHJjX2xvb2thaGVhZD00MCByYz1jcmYgbWJ0cmVlPTEgY3JmPTIzLjAgcWNvbXA9MC42MCBxcG1pbj0wIHFwbWF4PTY5IHFwc3RlcD00IGlwX3JhdGlvPTEuNDAgYXE9MToxLjAwAIAAAAAoZYiEABT//uzafgU3DFb59dMhveAAtyupp6YlYATtmCGq4lArFCfPfwAAAApBmiFsQS/+tSvvAAADMW1vb3YAAABsbXZoZAAAAAAAAAAAAAAAAAAAA+gAAAPoAAEAAAEAAAAAAAAAAAAAAAABAAAAAAAAAAAAAAAAAAAAAQAAAAAAAAAAAAAAAAAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAJcdHJhawAAAFx0a2hkAAAAAwAAAAAAAAAAAAAAAQAAAAAAAAPoAAAAAAAAAAAAAAAAAAAAAAABAAAAAAAAAAAAAAAAAAAAAQAAAAAAAAAAAAAAAAAAQAAAAABAAAAAQAAAAAAAJGVkdHMAAAAcZWxzdAAAAAAAAAABAAAD6AAAAAAAAQAAAAAB1G1kaWEAAAAgbWRoZAAAAAAAAAAAAAAAAAAAQAAAAEAAVcQAAAAAAC1oZGxyAAAAAAAAAAB2aWRlAAAAAAAAAAAAAAAAVmlkZW9IYW5kbGVyAAAAAX9taW5mAAAAFHZtaGQAAAABAAAAAAAAAAAAAAAkZGluZgAAABxkcmVmAAAAAAAAAAEAAAAMdXJsIAAAAAEAAAE/c3RibAAAAL9zdHNkAAAAAAAAAAEAAACvYXZjMQAAAAAAAAABAAAAAAAAAAAAAAAAAAAAAABAAEAASAAAAEgAAAAAAAAAARVMYXZjNjEuMTkuMTAxIGxpYngyNjQAAAAAAAAAAAAAABj//wAAADVhdmNDAWQACv/hABhnZAAKrNlEJsBEAAADAAQAAAMAEDxIllgBAAZo6+PLIsD9+PgAAAAAEHBhc3AAAAABAAAAAQAAABRidHJ0AAAAAAAAF1gAAAAAAAAAGHN0dHMAAAAAAAAAAQAAAAIAACAAAAAAFHN0c3MAAAAAAAAAAQAAAAEAAAAcc3RzYwAAAAAAAAABAAAAAQAAAAIAAAABAAAAHHN0c3oAAAAAAAAAAAAAAAIAAALdAAAADgAAABRzdGNvAAAAAAAAAAEAAAAwAAAAYXVkdGEAAABZbWV0YQAAAAAAAAAhaGRscgAAAAAAAAAAbWRpcmFwcGwAAAAAAAAAAAAAAAAsaWxzdAAAACSpdG9vAAAAHGRhdGEAAAABAAAAAExhdmY2MS43LjEwMw=="

func TestC2PA22Synthetic(t *testing.T) {
    self, err := os.Executable()
    if err != nil { t.Fatal(err) }
    tool := filepath.Join(filepath.Dir(self), "media-verifier", "c2patool.exe")
    binary, err := os.ReadFile(tool)
    if err != nil { t.Fatal(err) }
    const toolPin = "53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1"
    if len(binary) != 29233152 || fmt.Sprintf("%x", sha256.Sum256(binary)) != toolPin { t.Fatal("unexpected adjacent helper") }
    t.Cleanup(func() {
        after, err := os.ReadFile(tool)
        if err != nil || fmt.Sprintf("%x", sha256.Sum256(after)) != toolPin { t.Fatal("helper identity changed", err) }
    })
    data, err := base64.StdEncoding.DecodeString(c2pa22Source)
    if err != nil { t.Fatal(err) }
    if fmt.Sprintf("%x", sha256.Sum256(data)) != "9d206b4a904043454a7a40e6444a734965f3eb69a3fc0fc190aed8e60009d8dd" { t.Fatal("synthetic source identity differs") }
    dir := t.TempDir()
    source := filepath.Join(dir, "source.mp4")
    signed := filepath.Join(dir, "signed.mp4")
    manifest := filepath.Join(dir, "test.json")
    if err := os.WriteFile(source, data, 0600); err != nil { t.Fatal(err) }
    const claim = `{"claim_version":2,"title":"LAB327-SYNTHETIC","claim_generator_info":[{"name":"LAB327","version":"1.0"}],"assertions":[{"label":"c2pa.actions","data":{"actions":[{"action":"c2pa.created","digitalSourceType":"http://cv.iptc.org/newscodes/digitalsourcetype/digitalCreation"}]}}]}`
    if err := os.WriteFile(manifest, []byte(claim), 0600); err != nil { t.Fatal(err) }
    // The helper's existing laboratory default test signer; no private material
    // imported, no Windows trust store changed, no commercial signing claim.
    ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
    defer cancel()
    cmd := exec.CommandContext(ctx, tool, source, "-m", manifest, "-o", signed)
    cmd.Dir = dir
    if out, err := cmd.CombinedOutput(); err != nil { t.Fatalf("synthetic signing: %v %s",err,out) }
    before, err := os.ReadFile(source)
    if err != nil || sha256.Sum256(before) != sha256.Sum256(data) { t.Fatal("source mutated",err) }
    signedBytes, err := os.ReadFile(signed)
    if err != nil || len(signedBytes) == 0 || sha256.Sum256(signedBytes) == sha256.Sum256(data) { t.Fatal("signed fixture missing or unchanged",err) }
    t.Logf("C2PA22_SIGNED_SHA256=%x", sha256.Sum256(signedBytes))
    r,err := verifyVideo(signed)
    if err != nil { t.Fatal(err) }
    t.Logf("status=%v",r["status"])
    if r["status"] != "relatório de procedência disponível; confira a validação e o emissor" { t.Fatalf("report unavailable: %v",r) }
    report,ok := r["details"].(map[string]any)
    if !ok { t.Fatal("invalid report") }
    active,_ := report["active_manifest"].(string)
    manifests,_ := report["manifests"].(map[string]any)
    m,_ := manifests[active].(map[string]any)
    if active == "" || m["title"] != "LAB327-SYNTHETIC" || m["signature_info"] == nil { t.Fatal("manifest or signature absent") }
    state,_ := report["validation_state"].(string)
    results,_ := report["validation_results"].(map[string]any)
    validation,_ := results["activeManifest"].(map[string]any)
    hasCode := func(group,code string) bool {
        values,_ := validation[group].([]any)
        for _,raw := range values {
            item,_ := raw.(map[string]any)
            if item["code"] == code { return true }
        }
        return false
    }
    sigOK := hasCode("success","claimSignature.validated")
    bindingOK := hasCode("success","assertion.bmffHash.match")
    untrusted := hasCode("failure","signingCredential.untrusted")
    t.Logf("C2PA22_ACTIVE_MANIFEST=%s STATE=%s SIGNATURE=%t BMFF_BINDING=%t TEST_SIGNER_UNTRUSTED=%t", active,state,sigOK,bindingOK,untrusted)
    if state != "Valid" || !sigOK || !bindingOK || !untrusted { t.Fatal("expected cryptographic validation with untrusted test signer, not trust or truth") }
    after,err := os.ReadFile(signed)
    if err != nil || sha256.Sum256(after) != sha256.Sum256(signedBytes) { t.Fatal("verified asset changed",err) }
}
