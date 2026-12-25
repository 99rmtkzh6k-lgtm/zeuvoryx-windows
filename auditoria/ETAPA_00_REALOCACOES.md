# Etapa 00 — nove pares de realocação

| Git | Gerado | Blob Git | Blob gerado | Blob normalizado | Resultado |
|---|---|---|---|---|---|
| scanner.go | engine/scanner.go | a6541b87ad948f8a44d4702bd93253f9b21b87f3 | de0354f4608f6b0523fdb1f664593f4c410c885e | 6fab8477100e033e6ceb72e556959e0b03956b04 | diferente |
| scanner_test.go | engine/scanner_test.go | b7c888c1d33629f12e7ce2d764f1151593600564 | 748ce1cab95947d2b3d280cac42e3523f867d4df | b7c888c1d33629f12e7ce2d764f1151593600564 | CRLF |
| quarantine.go | engine/quarantine.go | 6a21fbb628c9ec54bff75feba4dcc91a947bf051 | bccb6029232c3057233c2a3da3e11c8ebfe6b742 | bccb6029232c3057233c2a3da3e11c8ebfe6b742 | diferente |
| pe.go | engine/pe.go | 4747a5fa134157970829b822c33d8397262cfa8c | 1dab9dd6a3c59ca332c4a5f585761b8fbcf41735 | 1dab9dd6a3c59ca332c4a5f585761b8fbcf41735 | diferente |
| zip_test.go | engine/zip_test.go | b2ce45450214706de77fbe1c8057b7770cd7062d | f61923eb0cffb87838f19a8cd7568b660c762fa5 | b2ce45450214706de77fbe1c8057b7770cd7062d | CRLF |
| ui.go | ui/ui.go | ead67826444145004e52229a3f51e7bf05c2e66b | 5cb4df71c0a9933ccd1d20b953c947c5293d7097 | ead67826444145004e52229a3f51e7bf05c2e66b | CRLF |
| index.html | ui/index.html | 05424f7e4883cd478fe0a3ecb5e3b9000fd2f34a | 73b1052f24ea19ac5f7113a4d5a6afe00dbf9c8e | 05424f7e4883cd478fe0a3ecb5e3b9000fd2f34a | CRLF |
| zeuvoryx_capa_4k.jpg | ui/assets/zeuvoryx_capa_4k.jpg | a2a95d604636f76bdcaf98c7df3ea3d8b27bdd29 | a2a95d604636f76bdcaf98c7df3ea3d8b27bdd29 | b430dcb6deb362211bb254f9117e26deb7c4983d | identico |
| zeuvoryx_painel_4k.jpg | ui/assets/zeuvoryx_painel_4k.jpg | a6ca82a9672cec5f2f1ea87605641a34774632a9 | a6ca82a9672cec5f2f1ea87605641a34774632a9 | 730787171df1b8d3b9d490e70923231d69e9c7dc | identico |

Não restaurar caminhos raiz automaticamente. Diferença residual exige revisão de contratos e testes; identidade de bytes não prova integração. Manifesto proibido: __pycache__/** e *.pyc (cache de execução Python; não distribuir). Nenhuma alteração funcional.
