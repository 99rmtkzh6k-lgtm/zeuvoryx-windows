# LAB327 | C2PA instalado | 27/12/2026 Brasília
Commit 0645ff00f7c8f27bcf3b258592c191a62da0cb38, [execução 52209669731](https://github.com/99rmtkzh6k-lgtm/zeuvoryx-windows/actions/runs/52209669731/job/161450389485), SUCCESS técnico. Nenhum artefato exportado.
Somente Windows efêmero e cópia 18013944570, ZIP sha256:e051bfeee57d69670b33dcbde6e8aded3e3853f376a85a6450a44933c34ee54b. Conferência do ZIP, membro único e hash instalado antes e após cada prova.
Inno Setup com proteção PA25, sonda Go de teste no lugar do aplicativo, verifyVideo nativo e MP4 sintético. Não é produto completo nem prova de confiança do emissor. Certificado de desenvolvimento não confiável. Sem promoção ou abertura P-A.
Instalação e reinstalação passaram. Desinstalação com ressalva: a chave pai HKLM\SOFTWARE\ZEUVORYX estava ausente e ficou vazia (0 subchaves e 0 valores). O teste registrou a chave separadamente, sem reprovar a execução. Nenhuma correção ou exclusão manual. Pasta, arquivos, atalho e chaves específicas ausentes. Zero processos pelos nomes consultados na coleta. Arquivo sintético de usuário preservado. Sem varredura global de resíduos. Parada para decisão do idealizador.

## Recortes do log em UTC
```
2026-12-28T02:28:44.9884925Z Custody verified 53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1 29233152
2026-12-28T02:29:07.1511472Z FIXTURE_ONLY {"media-verifier/c2patool.exe": {"sha256": "53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1", "bytes": 29233152}, "signed.mp4": {"sha256": "739d0b57433bda590f79f39cd67b8432293c05d78015bd75c372e0ec0556959c", "bytes": 5217}, "ZEUVORYX-3.0.27-LAB.exe": {"sha256": "66dc37784e042f694c8a42601902a8aeb67de6a4f3f2c4b01176d46ba98f3f24", "bytes": 22130176}}
2026-12-28T02:29:10.3089342Z PA25_FIXTURE_ONLY_SHA256=44521732922deea2a688d0000ebfb7a4897b358789515acedef22f5a4a2ce5e5
2026-12-28T02:29:18.5606132Z PA25_AUTHENTICATED_REINSTALL
2026-12-28T02:29:18.6109163Z PRE_USE installed 53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1
2026-12-28T02:29:18.8088820Z     positive_lab_windows_test.go:12: urn:c2pa:1fd35f80-cb36-48e7-a852-f901293d4522 LAB327-SYNTHETIC Valid [map[code:signingCredential.untrusted explanation:signing certificate untrusted url:self#jumbf=/c2pa/urn:c2pa:1fd35f80-cb36-48e7-a852-f901293d4522/c2pa.signature]]
2026-12-28T02:29:18.8096909Z --- PASS: TestLabPositive327 (0.18s)
2026-12-28T02:29:18.8381692Z VERIFIED installed 53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1
2026-12-28T02:29:22.4396904Z PA25_AUTHENTICATED_REINSTALL
2026-12-28T02:29:22.4844233Z PRE_USE reinstalled 53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1
2026-12-28T02:29:22.6669016Z     positive_lab_windows_test.go:12: urn:c2pa:1fd35f80-cb36-48e7-a852-f901293d4522 LAB327-SYNTHETIC Valid [map[code:signingCredential.untrusted explanation:signing certificate untrusted url:self#jumbf=/c2pa/urn:c2pa:1fd35f80-cb36-48e7-a852-f901293d4522/c2pa.signature]]
2026-12-28T02:29:22.6680732Z --- PASS: TestLabPositive327 (0.17s)
2026-12-28T02:29:22.6965477Z VERIFIED reinstalled 53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1
2026-12-28T02:29:23.6357092Z RESIDUE {"C:\\Program Files\\ZEUVORYX":false,"C:\\Program Files\\ZEUVORYX\\media-verifier\\c2patool.exe":false,"C:\\Program Files\\ZEUVORYX\\ZEUVORYX-3.0.27-LAB.exe":false,"HKLM:\\SOFTWARE\\ZEUVORYX\\LAB327-PA25":false,"HKLM:\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\ZEUVORYX.Desktop.AS00.LAB_is1":false,"C:\\ProgramData\\Microsoft\\Windows\\Start Menu\\Programs\\ZEUVORYX SHIELD LAB.lnk":false,"running":0}
2026-12-28T02:29:23.6365639Z NEW_PARENT_KEY=True
2026-12-28T02:29:23.6423520Z PARENT_COUNTS 0 0
2026-12-28T02:29:23.6440720Z USER_SENTINEL_PRESERVED
```
