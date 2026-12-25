# Etapa 00 — autenticação PR2/PR3 — 24/12/2026

Hipótese do idealizador confirmada. Commit 68ba7c44910fb5112e00220815c2af2d3b5cd45d contém audit/pr2-reference.patch (13738 bytes, blob da052b4514140382ab1abc48acedd8eff5c700dd) e audit/pr3-product.patch (17447 bytes, blob 982da55e16a1c1dfd3cf6b03b8d1b6b0a7cca1a1). SHA256 recalculados sobre conteúdo remoto UTF8: PR2 410227f736c1ed28aa5d98782e8a4779590b828ad90854810756ae013d26a69b; PR3 770b2974eca7d8a582a9176a99dee1210f9aa9d85ad91b94ab8ef69e34d742e5. Implementação SHA256 conferida com vetor abc conhecido. Workflow .github/workflows/pr3-versioninfo-fix.yml blob 1a7c0fe9d6eba68cd31987d7176950deec6cccd8 extrai audit/pr3-product.patch e verifica hash 770b antes de aplicar. Identidade resolvida; não são equivalentes em bytes.

PR2: engine/archive_pr2.go, engine/archive_pr2_test.go, engine/full_memory_pr2_test.go, engine/progress_pr2.go, engine/progress_pr2_test.go, engine/scan_upgrade_integration_test.go, engine/scanner.go, main.go, olympus_test.go.
PR3: engine/archive_pr2.go, engine/archive_pr2_test.go, engine/compat_pr3_test.go, engine/full_memory_pr2_test.go, engine/progress_pr2.go, engine/progress_pr2_test.go, engine/scanner.go, main.go.
Sete destinos comuns; dois exclusivos PR2 e um exclusivo PR3. Cobertura equivalente U; não restaurar jogos excluídos por nome de teste histórico. Nenhum patch reaplicado.

Etapa 00 aberta: comparação Git vs gerado, 37 conflitos, 17 recuperações, 133 vínculos semânticos e exclusões por conteúdo ainda pendentes. Etapa 01 bloqueada. Sem compilação ou alteração de produto.
