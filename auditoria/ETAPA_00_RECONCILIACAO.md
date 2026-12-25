# Etapa 00 — autenticação e reconciliação — 24/12/2026

Estado PARCIAL/BLOQUEADO. Fonte histórica candidata bf633fe1a640174ece4e3872fde3bcd54adf59a4; recuperação 0bc833b65cc6d28b436465f77c89ff37bbd32a60; merge base 2899f3e97b6383338a48073ff63ea518bfc0d228. API compare confirma 506 commits à frente e 224 atrás, não contagem de arquivos. Árvores recursivas não truncadas: 407/132 entradas incluindo diretórios; 365/111 folhas. Classificação preliminar por caminho, blob Git e modo, não aprovação de conteúdo. {"manter candidato: revisar integração":271,"manter idêntico":57,"conflito: revisar conteúdo e precedência":37,"recuperar seletivo: revisão necessária":17}. Não há SHA256 individual recalculado. Fonte gerada run 51602735090 commit 68ba7c44910fb5112e00220815c2af2d3b5cd45d branch lab-pr3-version-audit-3.0.27; sucesso histórico, ZIP 17773989615 hash registrado no manifesto, bytes não relidos nesta etapa. Não confundir árvore Git com fonte gerada. Candidato funcional definitivo U.

PR2 run 51384092574 commit 1590bd997ac643ce6f917f50ecfdaf46a81de01a; PR3 run 51389356429 commit edf5e2050cdf708f20228ec9b9216ea0ba64fdc9. Referência audit/pr2-reference.patch em f5087b7852cdc0fd4bbcb540d2bb6ca8b943c985 blob da052b4514140382ab1abc48acedd8eff5c700dd; script fixa SHA256 410227f736c1ed28aa5d98782e8a4779590b828ad90854810756ae013d26a69b. Patch 770b2974eca7d8a582a9176a99dee1210f9aa9d85ad91b94ab8ef69e34d742e5 não recuperado em bytes nesta etapa; equivalência U. Nenhum patch aplicado.

## Diff integral preliminar
| Caminho | Blob candidato | Blob recuperação | Classificação |
|---|---|---|---|
| .gitattributes | 6dd61f8b61f4a064881685e926a2842b15b89b31 | — | manter candidato: revisar integração |
| .github/workflows/amsi-provider-lab.yml | 05f2c1cb1a056f9220a086afd3814d8f8e3a7169 | — | manter candidato: revisar integração |
| .github/workflows/assistant-guide-windows.yml | 0bcf2eded918c09cd459331529979e1b7206b974 | — | manter candidato: revisar integração |
| .github/workflows/assistant-local-windows.yml | a0d23c128aea54c66bd30157d7cd53d0909cc428 | — | manter candidato: revisar integração |
| .github/workflows/drop-seed.yml | f53282dd058fe0be4126b3d6b351fd4f2b42b6ac | f53282dd058fe0be4126b3d6b351fd4f2b42b6ac | manter idêntico |
| .github/workflows/lab-build53.yml | 2d108a077c47a1cb299819f862deb3cccdde168b | — | manter candidato: revisar integração |
| .github/workflows/lab-classics-03.yml | 39d4ae1d2f2c1563411b2a8d18292eb345bb2004 | — | manter candidato: revisar integração |
| .github/workflows/lab-classics-04.yml | aacfe99fffc635f01c31b07a6f5b53d1eef04432 | — | manter candidato: revisar integração |
| .github/workflows/link-regression.yml | 9f918133db7302fd7f2ebde4b7ab09a016012d75 | 9f918133db7302fd7f2ebde4b7ab09a016012d75 | manter idêntico |
| .github/workflows/macintosh-build.yml | 06d0785fb0bce09d8480fbfe7504d7f4ad2c176b | 06d0785fb0bce09d8480fbfe7504d7f4ad2c176b | manter idêntico |
| .github/workflows/own-engines-lab.yml | 0a507246d97c3910991202dfd75d70fa60749ead | — | manter candidato: revisar integração |
| .github/workflows/public-ioc-lab.yml | fa88be8e5af8f4c3ee6bd28e5d02ebbd8f553da9 | — | manter candidato: revisar integração |
| .github/workflows/security-lab.yml | 53cdf77109dc4973a3468622c745e1e8541b121f | d79e20f3ac51f11994960badf69c7df14d183ee0 | conflito: revisar conteúdo e precedência |
| .github/workflows/test-scanner-only.yml | 7ef0eab53e1fad16b30476799aed6db80bf7d1ca | 7ef0eab53e1fad16b30476799aed6db80bf7d1ca | manter idêntico |
| .github/workflows/windows-audit-fix.yml | 83f03c443dc45a02bb167fcf1644243e69244963 | 8eb977d5c4375fcd7ada3c5bea46cd493a2387c1 | conflito: revisar conteúdo e precedência |
| .github/workflows/windows-build-lab-305.yml | 6e9328a10d855c2d4af4194137b58c0b04d1cc3f | 3d424185f4b65ab0fda74f961d0699884ee812aa | conflito: revisar conteúdo e precedência |
| .github/workflows/windows-build-lab-306.yml | 2baa98c8a4396289fb6c3dc177687b5137e394a8 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-307.yml | 201a8a40a8a3097b387e75ed6923baeef69ad01e | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-308-active-ai.yml | e4948e2bd1ca8a4896f6628905dad4ac336c7e42 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-308-integrated.yml | 5d537823fb7570ec222b77bd86e9989e0f3bf7a6 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-308-layered.yml | b6df99ee9bd1393c8d081a82532f7b6d10573e20 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-308.yml | 7b342cc32e458d2e114fabff995a6ba04ccdffae | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-309-install.yml | 591d2e8637b4c4451c49fa011c2477d1208e8d78 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-309-live.yml | d90ad7c57d0b2efdad0726f1656872cd31b874df | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-309.yml | 92c271faec5ce72f990ef79dc638ccc069fbd9b0 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-310.yml | c1dc5d1ea388cff6aa754b916c7d1ff7d15a381d | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-311-signatures.yml | c280857c91c35f5488809a74927f5a03010c29a2 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-312-integrated.yml | f3d85ca4f477a9f485825d5b1284781dd694d9c8 | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-313-consolidated.yml | 3fd6064c83d42346c8f11fe07ce5b779d198beba | — | manter candidato: revisar integração |
| .github/workflows/windows-build-lab-314-bundled.yml | 8638c9f2f023d31db7f75032fa48fe04602b8d99 | — | manter candidato: revisar integração |
| .github/workflows/windows-build.yml | 68c0f5fbdacaf4b9d080f63d4268b8d5bb43e7e2 | 475afd4e23e5cae0d909b7e73e04fdd7b2756e27 | conflito: revisar conteúdo e precedência |
| .github/workflows/windows-olympus-p0.yml | 458871f095b858088416aac311fffbfe94c1e7e6 | c059e38b8c09464ee5a6de09d8aac540e075749f | conflito: revisar conteúdo e precedência |
| .github/workflows/zeus-support-light.yml | a785c24c2476872aa2358650933cdadb0ec7a5f5 | — | manter candidato: revisar integração |
| .github/workflows/zeuvoryx-candidate-326.yml | 122889c5a04b289c38c41dbe6e068ec5a20bd83e | — | manter candidato: revisar integração |
| .github/workflows/zeuvoryx-correction-regression.yml | c18d83f5a3169a0fac2218a89ae406cdbc5f645d | — | manter candidato: revisar integração |
| ABOUT_GITHUB.md | 251a0fbd929169f8908b95f5d14bf64327edf98e | 1306d6d5e6ec05e5179b2be4921b6a10a6577b0c | conflito: revisar conteúdo e precedência |
| ADENDO_PETREO_AUDITORIA_2026-11-26.md | — | 69490f034bb99c37842c494354673998ce6d84ca | recuperar seletivo: revisão necessária |
| AGENTS.md | d5b258431371fb2c39d1b7ca7e7d8b8c651761c7 | ae6b109d134b95105d2eb5eeb7ec8cf3db703057 | conflito: revisar conteúdo e precedência |
| AUDITORIA_CAMPO_2026-11-25.md | 364c3e6c3a94f1f3c8aa1d8c26485e552f76d089 | a770cc206092ab0a2344041cc82d844d7d9546c7 | conflito: revisar conteúdo e precedência |
| AUDITORIA_CAMPO_319.md | 0368ba7ee1ed15956d87b3c08fd2f3f23ac9caf3 | — | manter candidato: revisar integração |
| AUDITORIA_CAMPO_321.md | 83a0b68bc4b10ea95b72dd281eb61493bd8d574a | — | manter candidato: revisar integração |
| AUDITORIA_HISTORICA_CI_2026-11-26.md | — | 933c294e46cebcafd4949be91f4d35084e36c120 | recuperar seletivo: revisão necessária |
| AUDITORIA_LICENCAS.md | 2b41685d9f84670e69c0dfc5477a8515ef739e15 | 6b8c98b65724177f531f971ab8516ecf57f7960d | conflito: revisar conteúdo e precedência |
| AUDITORIA_MOTORES_2026-11-26.md | 141e7f264c659022187af63495111d10aedf458a | — | manter candidato: revisar integração |
| AUDITORIA_MULTI_IA_2026-12-22.md | 00661685d67650c1b0987de59f26b71f63f085f7 | — | manter candidato: revisar integração |
| BUNDLED_314_LAB.md | 6d71b19ac0f39b931f4b04b8f5de30c015e0e3c0 | — | manter candidato: revisar integração |
| CENTRAL_SEGURANCA_318.md | 218437ae8c5578f560f58de35b4ddcca066b615f | — | manter candidato: revisar integração |
| CHANGELOG.md | cc9c8b7a2593b278dc00dc4fec5f627e40563394 | d0dac130b6e993e0f840dc5e81868e17271ca29b | conflito: revisar conteúdo e precedência |
| CHECK4_SCOPE.md | dd692824cd809f4e190107f1ecada9cbd48614f3 | — | manter candidato: revisar integração |
| CLAMAV_NOTICE_314.txt | 6fa8fcb2bb1779389ed821a80958c0b68fb9f64e | — | manter candidato: revisar integração |
| COMANDO_SUPREMO_32_ARTIGOS_2026-11-26.md | f11f02e93992dba1bf67b394b3eda094190540b9 | — | manter candidato: revisar integração |
| COMANDO_UNIFICACAO_2026-11-26.md | — | 5fd03537593131303c781af3393d32b6180f49e0 | recuperar seletivo: revisão necessária |
| CONSOLIDATED_313_LAB.md | 0998efa1bd8ec4730587e4423a9ba57044244da6 | — | manter candidato: revisar integração |
| GLOBAL_SECURITY_INTELLIGENCE.md | 33d8c9d9eb3b592cd472e4d3ff43a984bc8b5cb9 | 33d8c9d9eb3b592cd472e4d3ff43a984bc8b5cb9 | manter idêntico |
| IDENTIDADE_VISUAL.txt | 108daa17407578b5bae23d08485176143c4a6b51 | 108daa17407578b5bae23d08485176143c4a6b51 | manter idêntico |
| INSTRUCOES_GITHUB.txt | 87668b198b236a518e454819c1388529e7a078f8 | 377eed5c7f9ade6908ff3097c4ec15d6b45a9b2f | conflito: revisar conteúdo e precedência |
| LAB-BUILD51-DOSSIE.md | 5532a4d62f42d9442f70ed1dd4f7b773bd07f959 | — | manter candidato: revisar integração |
| LAB303_BUILD.md | ba3476a57613520d0db3461a6590226755fec063 | ba3476a57613520d0db3461a6590226755fec063 | manter idêntico |
| LEIA-ME.txt | f15c845146f86d3ecfe8cacf4a7f2fb3d36c53c9 | fb52d1093904e5de17d6e1ca32e72f8ef92f15d1 | conflito: revisar conteúdo e precedência |
| MAPA_REPOSITORIO.md | 52ca538fc72764769f3a04a3c9f067e37d9f02c7 | e7e20bd63b54afbe2a6eb35e5beeb900ccb03673 | conflito: revisar conteúdo e precedência |
| MATRIZ_MESTRE_2026-11-26.md | 05b830f6befda4929b1c873b673fea28f2375ef1 | — | manter candidato: revisar integração |
| MEMORANDO_DESENVOLVIMENTO.md | 70a69bea3d5babb40f568a559050e68f23fb0f83 | 8cde372be5fabc9eee8fcc61cb889e0a89abdbad | conflito: revisar conteúdo e precedência |
| OPERACAO_LAB_320.md | 357748f8a041c4fb2936941348465e7c42cc29f9 | — | manter candidato: revisar integração |
| PASSO-WORKFLOW.txt | 6e98af2d6f5ceb9c46fbf8067365c4a4e4225cbe | 6e98af2d6f5ceb9c46fbf8067365c4a4e4225cbe | manter idêntico |
| POLITICA_EXTENSOES_CLAMAV.md | 98dab77413fcb485eec6eda99136dfe54923bc40 | cc9c9d603c941e987a6117943d1905e0a54be8f9 | conflito: revisar conteúdo e precedência |
| PROTOCOLO_INTEGRACAO_GITHUB.md | bbabb1a7013b2b4ff33937fb1f2393d65f9498a8 | 7f1e57e79f21873a5da929966d57f7d6e4e71b03 | conflito: revisar conteúdo e precedência |
| RASTREABILIDADE_32_ARTIGOS_2026-11-26.md | c6d278c089e29d65c1c09314529446cadc61b9dc | — | manter candidato: revisar integração |
| README.md | 814daee70982e0b825ef6308fee4896711f6d87d | ed7ed0d4101f37fa483030a0b253c09035ecf225 | conflito: revisar conteúdo e precedência |
| REQUISITOS_E_PENDENCIAS.md | abbd77f6ff9cbe4924989be4dca6e2eae601beac | 4c718436f44af9797b59b58eb64bce9a699a4144 | conflito: revisar conteúdo e precedência |
| SECURITY_LAB_3.0.3.md | 5f18355763773072e86f5163bb1c7ab2f1f32606 | 5f18355763773072e86f5163bb1c7ab2f1f32606 | manter idêntico |
| SIGNATURE_311_LAB.md | 485c5b8a0b8b1d3c3074252c1f5732d7ff3d378e | — | manter candidato: revisar integração |
| SIGNATURE_312_LAB.md | cf9137406780b547c2547f52036926a05d2a2c2c | — | manter candidato: revisar integração |
| TEMPLATE_NOVO_JOGO.md | 2e008b67ea7049bbc7d94fbbbb468f3e6b31a079 | — | manter candidato: revisar integração |
| TERMOS_EXTENSOES_ZEUVORYX.txt | 2b390d343ae43386913472f4836e832d70ffe164 | 6b06c9163dc908213f34908b6688596c0999e415 | conflito: revisar conteúdo e precedência |
| THREAT_INTELLIGENCE.md | f27fa799a4f18d56e079be82444d20a19ea0628a | f27fa799a4f18d56e079be82444d20a19ea0628a | manter idêntico |
| UPDATE_CENTER.md | f8b3985b67ded7f6f61633f5b6b2d5b29eeb0b16 | d89a6b8f4544cdd592029050d905e8139b393c18 | conflito: revisar conteúdo e precedência |
| adaptive/activity.go | c0a9ea156112e64a04cdea84790726b2f2065e41 | — | manter candidato: revisar integração |
| adaptive/activity_test.go | d088ac9dd62dcf285c763af3016ed530f66c6797 | — | manter candidato: revisar integração |
| adaptive/features.go | 612f9d07d7758606de074c6c7b1bcdb512d9ad6d | 612f9d07d7758606de074c6c7b1bcdb512d9ad6d | manter idêntico |
| adaptive/lab.go | 548e2b2f019663bab57842b9893e3ad106054fc4 | 548e2b2f019663bab57842b9893e3ad106054fc4 | manter idêntico |
| adaptive/lab50.go | 50b586f5139824e3c8216ad3572ad0ff11b199d7 | 50b586f5139824e3c8216ad3572ad0ff11b199d7 | manter idêntico |
| adaptive/lab50_test.go | 46e985a7d3cd484d4da9540f19988e1a20c487f1 | 46e985a7d3cd484d4da9540f19988e1a20c487f1 | manter idêntico |
| adaptive/lab_test.go | bb470135b9a8fe4edeef442e7abd4a45a7ed7606 | bb470135b9a8fe4edeef442e7abd4a45a7ed7606 | manter idêntico |
| adaptive/model.go | 19169a0b5c95d6932099d1e22f62fb6f61aa4830 | 19169a0b5c95d6932099d1e22f62fb6f61aa4830 | manter idêntico |
| adaptive/model_test.go | 6b7083e64a4eb6be0e67aa2c699141c541551f89 | 6b7083e64a4eb6be0e67aa2c699141c541551f89 | manter idêntico |
| adaptive/review314.go | 2b130240ee48d47d694920a9163f964c15723d1a | — | manter candidato: revisar integração |
| adaptive/review314_test.go | 0e001b1738562f6ed109a2f1a7f261b6241e00dd | — | manter candidato: revisar integração |
| adaptive/stress20_test.go | e660e46571dbf83fbe477b01c36685c8b583e380 | e660e46571dbf83fbe477b01c36685c8b583e380 | manter idêntico |
| alert310_windows.go | e5ddfc5eafdbfac9f6dcb347acce558e32b5f7d2 | — | manter candidato: revisar integração |
| assistant_lab/ACEITE_COMERCIAL.md | cff53e04be47c1fc0f852bdcd18a0b6b92eb0e8f | — | manter candidato: revisar integração |
| assistant_lab/IA_LOCAL_WINDOWS.md | bb9da5461350ac947ab505301b99cb057637e566 | — | manter candidato: revisar integração |
| assistant_lab/README.md | cba45b11ff28fe3bdc536aeeb3cdfcc240c65fd9 | — | manter candidato: revisar integração |
| assistant_lab/ci_contracts.py | 3c88e5c4a676661f0945c1ed5f67cc0e54c1dfef | — | manter candidato: revisar integração |
| assistant_lab/companion.js | 15ad1c484466f2c9abe74e98f66c913db5447154 | — | manter candidato: revisar integração |
| assistant_lab/companion.test.cjs | 80fa9ef6b3d1054242c3db2b27d76d29013e930d | — | manter candidato: revisar integração |
| assistant_lab/companion_profile_windows.go.txt | 2c05afb92e1baae8aa5a4cb0977787b5099b8fea | — | manter candidato: revisar integração |
| assistant_lab/companion_profile_windows_test.go.txt | bac05cbaacaaa7ea83822d4f9a5dda798ecd785d | — | manter candidato: revisar integração |
| assistant_lab/core.cjs | e71deb272781d01b24ca2c6aeffa3378fc46708a | — | manter candidato: revisar integração |
| assistant_lab/core.test.cjs | 5016b20dfe1b16b18f3a6aa6ae81e21bab09f829 | — | manter candidato: revisar integração |
| assistant_lab/guide.js | 4216295d0d96a7ea748bfa23f4fa0e880542ed78 | — | manter candidato: revisar integração |
| assistant_lab/guide.test.cjs | e5d37022dc514d22b64d67cf7e5f1afa7a03c5bf | — | manter candidato: revisar integração |
| assistant_lab/local-profile.cjs | f1c212d0633300bf52ebb063a7b595a941c8cc89 | — | manter candidato: revisar integração |
| assistant_lab/local-profile.test.cjs | a9563c0de03e3840e6b0c73545c34badf3f5dc84 | — | manter candidato: revisar integração |
| assistant_lab/prepare_candidate326.py | 847993cff4b1112851f70726911f0057e166e2e1 | — | manter candidato: revisar integração |
| assistant_lab/prepare_companion.py | c51664a3026d30406468fe4b228e4b9d46a659e8 | — | manter candidato: revisar integração |
| assistant_lab/prepare_guide.py | aaa29eeaa246ba806643a7590b047e63f044032f | — | manter candidato: revisar integração |
| assistant_lab/run_webview_audit.ps1 | 0f2679500fd5b4ac44cf00126f87ace273abfd10 | — | manter candidato: revisar integração |
| assistant_lab/test_ai_scanner_coexist.py | 2408393f30c4953005c53d2d063654018d1773be | — | manter candidato: revisar integração |
| assistant_lab/test_companion_browser.py | afa445f23446017e487fa67ed937b72ccaf5ff97 | — | manter candidato: revisar integração |
| assistant_lab/test_engine_receipts.py | f42e5c0d0a96a4f6393946bb1562f9e77794caf0 | — | manter candidato: revisar integração |
| assistant_lab/test_guide_browser.py | 21cc4dcb5f0741bf121c77b5fbf83686beb0a08f | — | manter candidato: revisar integração |
| assistant_lab/test_registry_browser.py | 77e311543e3c65995999d847ec37569fb0ed7c5d | — | manter candidato: revisar integração |
| assistant_lab/test_webview2_candidate.py | c5330ef1fb6d080d83bc026c2636c8c4c161bbb5 | — | manter candidato: revisar integração |
| assistant_lab/zeus_audio_windows.go.txt | 2b4ba4743977dcba2cfa37cb5ac220ba0bfede48 | — | manter candidato: revisar integração |
| assistant_lab/zeus_registry.json | 64f6269e9e1aecc02a505aabf8cd231d1bc1cc91 | — | manter candidato: revisar integração |
| assistant_lab/zeus_registry_check.cjs | 28aa8f76fa4665b59129f45f9eee4dcd6eee177c | — | manter candidato: revisar integração |
| audit/audit.go | 085e60cf7a56181a34909806ecd1349d692d5303 | 2b0b08d53f58a14380df6f5edca1641ff79bf42b | conflito: revisar conteúdo e precedência |
| audit/audit_test.go | 87ef12a57f5d4317dd4b2a94373edf2675a7e7a2 | 87ef12a57f5d4317dd4b2a94373edf2675a7e7a2 | manter idêntico |
| auditmetrics/metrics.go | f577300b6f520aa413f37438938953d484a32d5d | — | manter candidato: revisar integração |
| auditmetrics/metrics_test.go | 6598be540cf9e3f31e810a02aa9d02f87b036209 | — | manter candidato: revisar integração |
| behaviorwatch/behavior.go | c9542905d725c11953c9e068430ff0e51c4fabd1 | — | manter candidato: revisar integração |
| behaviorwatch/behavior_test.go | db0ab820b9a2a056fb961e2a676172211f117b19 | — | manter candidato: revisar integração |
| behaviorwatch/network.go | c6147db8f60b998c02c5f91b76b19497a3be983c | — | manter candidato: revisar integração |
| behaviorwatch/network_test.go | eb773251c840c1a0b04b4919c420613dc6897150 | — | manter candidato: revisar integração |
| build48_windows_test.go | 630a3e3eed51c8fe8937a9dab188c7b97ce00137 | — | manter candidato: revisar integração |
| change_monitor315_windows.go | 684f2da44948e6c93bdb44cbe76d043e3cd60670 | — | manter candidato: revisar integração |
| changeguard/scheduler.go | 373faa32567633a72c356935119e072eca5bab13 | — | manter candidato: revisar integração |
| changeguard/scheduler_test.go | a6666e1a2b2dd634aca7c464de9f47ae5a8a0583 | — | manter candidato: revisar integração |
| changeguard/tracker.go | ac68f952808bb77c1fcf7d69d77628062c34c7eb | — | manter candidato: revisar integração |
| changeguard/tracker_test.go | 54258fdb85a27da4339ed2f2ad7832983959d29d | — | manter candidato: revisar integração |
| changeguard/watch_windows.go | a86cb887ebd4d969de8b76dffd7b4c33e03ad7d6 | — | manter candidato: revisar integração |
| changeguard/watch_windows_test.go | beb1f778557b75b66c2adddaa90e2011b747afeb | — | manter candidato: revisar integração |
| cmd/adaptive-lab/main.go | ff97e4f92bf0c3763260a74ef080a9ba239b1001 | ff97e4f92bf0c3763260a74ef080a9ba239b1001 | manter idêntico |
| cmd/adaptive-lab50/main.go | 87ece5b7c2d6f86308fb68793f6ccdb6035e3481 | 87ece5b7c2d6f86308fb68793f6ccdb6035e3481 | manter idêntico |
| cmd/drop-seed/main.go | ea359e5fae0c342556b20468fcd876db4406f9fa | ea359e5fae0c342556b20468fcd876db4406f9fa | manter idêntico |
| cmd/sign-release/main.go | ac021a8ccdd93f439da8dc58e107d2d886d5345f | ac021a8ccdd93f439da8dc58e107d2d886d5345f | manter idêntico |
| comparar_relatorios.py | 0c1a93b06b3c0ff3ad15ac65b206d138859d8d89 | 0c1a93b06b3c0ff3ad15ac65b206d138859d8d89 | manter idêntico |
| docs/.nojekyll | — | e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 | recuperar seletivo: revisão necessária |
| docs/en.html | — | e839ae7130c724d2dc5bf183562e0245f9b16599 | recuperar seletivo: revisão necessária |
| docs/es.html | — | 14076625e3773f3de09060488c9d87693abc68f6 | recuperar seletivo: revisão necessária |
| docs/index.html | — | 877262e6420aece309561976b18380af01098fd6 | recuperar seletivo: revisão necessária |
| docs/ja.html | — | 4d153e0addbcd1f061dd52c6a9171a10f4f2ae34 | recuperar seletivo: revisão necessária |
| docs/pt-br.html | — | 3eb4186c738e7d4214253aa5ddb7dc43313d4059 | recuperar seletivo: revisão necessária |
| docs/sitemap.xml | — | 8b999541fbd6e251b7b6e0a3131a583685b1c0af | recuperar seletivo: revisão necessária |
| docs/style.css | — | 7bae92c2d66e452fb689358ccf8b5b803bd79ca3 | recuperar seletivo: revisão necessária |
| driveopt310_windows.go | ed249900cf471738b684fa98c709c9721094cfe5 | — | manter candidato: revisar integração |
| driveopt310_windows_test.go | 6eee77acf50d109fb84dae6237ea8fa603393f98 | — | manter candidato: revisar integração |
| engine/ai308_integration_test.go | ebfd0a1294b68cefcef68c9fffeeb75bf5de4c43 | — | manter candidato: revisar integração |
| engine/live_report309.go | 0de9e23b0d5496b99bd48ec74f01eb44bedcebb9 | — | manter candidato: revisar integração |
| engine/scan308_test.go | 8bdc8cefb9bc073761aeb59c1a1ec766a0a4c272 | — | manter candidato: revisar integração |
| engine_receipts.go | de3fafc164ea5e15f5a60e18deeb5831f805eeaa | — | manter candidato: revisar integração |
| engine_receipts_test.go | f9e675466dec7b7d15ce4e183030465ae25a04a4 | — | manter candidato: revisar integração |
| familygate/network.go | f7beca4c0607feadf209252b7016d53713e1a245 | — | manter candidato: revisar integração |
| familygate/network_test.go | d80a7b5bef41e06bcdb819d61bc0d9bef7522697 | — | manter candidato: revisar integração |
| familygate/policy.go | e8d40dcdc9bb99751fce9bdc6acbd03778779aa6 | — | manter candidato: revisar integração |
| familygate/policy_test.go | 96bda4ef7e6664c7d9d41e6f60c9c73a5c83487c | — | manter candidato: revisar integração |
| fieldlearn/evidence.go | e97771802e679e24133c8dc12e28429ac1ebda01 | — | manter candidato: revisar integração |
| fieldlearn/evidence_test.go | 2912cc02b402469d81ac72d26174d24494050650 | — | manter candidato: revisar integração |
| fieldlearn_windows.go | c44261874a27ff75a7d0eaf8b1c6d1a75bc36e06 | — | manter candidato: revisar integração |
| globalintel/daily314.go | 5d62d423c40ec65e9a3d8e4b00e614fc47b40b51 | — | manter candidato: revisar integração |
| globalintel/daily314_test.go | 17b1088871d1e2c17c36b1e587c7bde7c0447fa6 | — | manter candidato: revisar integração |
| globalintel/feed.go | 1e74bf3ae336b8b6773eb88009178706c224b769 | cfad5d57972373d0597fc006a355c4ba27bf3f4a | conflito: revisar conteúdo e precedência |
| globalintel/feed_test.go | 31ed33c1b911b42b8a5b512a96455ddd27fa3491 | 31ed33c1b911b42b8a5b512a96455ddd27fa3491 | manter idêntico |
| globalintel/link.go | 5fdd23ded15fce481791a774b0a5e01b4571e60a | — | manter candidato: revisar integração |
| globalintel/link_test.go | e12ef69a85cb5a89f3b318c0c70a6e37a43eb22e | — | manter candidato: revisar integração |
| globalintel/seed.go | 2311a0d5c81ce65a14e3baaa35390fe522d2b65c | 2311a0d5c81ce65a14e3baaa35390fe522d2b65c | manter idêntico |
| globalintel/seed/README.txt | 6e117965e7e6cf317508095b257f3a1cc5e0d29e | 6e117965e7e6cf317508095b257f3a1cc5e0d29e | manter idêntico |
| go.mod | 4ab7b20e2ace9a23c319a6084e2c297b2b03eb32 | 7f2d41f5df508edd9ccc20c6450232440435d370 | conflito: revisar conteúdo e precedência |
| help_articles.json | dc268b700354125c535144112915538914935974 | — | manter candidato: revisar integração |
| help_search.js | 69c28d46ec782e68e55346378a96574fe5e01eb1 | — | manter candidato: revisar integração |
| help_search_test.js | c9827dfbbc7b1140036a48fd8349a401fbeed641 | — | manter candidato: revisar integração |
| impact/snapshot.go | 811b7abfdb19cac1fb8bba35b8d1706ed70e8af3 | 811b7abfdb19cac1fb8bba35b8d1706ed70e8af3 | manter idêntico |
| impact/snapshot_test.go | cf4d746f754b9bf817c70ec95e6eb813dd500f6e | cf4d746f754b9bf817c70ec95e6eb813dd500f6e | manter idêntico |
| index.html | 05424f7e4883cd478fe0a3ecb5e3b9000fd2f34a | 05424f7e4883cd478fe0a3ecb5e3b9000fd2f34a | manter idêntico |
| lab/COMPARATIVE_PROTOCOL_2026-11-25.md | 08f696832ba23f178c0ddcfd60e345a34836cb6f | — | manter candidato: revisar integração |
| lab/PUBLIC_IOC_2026-11-25.md | 5d79d0f8f66e6b69ab7524563820096ec98113e1 | — | manter candidato: revisar integração |
| lab/README-Classics03.md | 9121ee9de5bab39111c43c083a2696791e69c7e5 | — | manter candidato: revisar integração |
| lab/README-Classics04.md | 7697d0c8e9f2d9b476c263b9cb5c48f84e910293 | — | manter candidato: revisar integração |
| lab/autoreport315_windows.go.txt | 88fc216052441727835027c190fdf8f60f8ca2ae | — | manter candidato: revisar integração |
| lab/behavior313_windows.go.txt | a7c86ce32a1984812ba3e060bd743d46d9f18db8 | — | manter candidato: revisar integração |
| lab/bundle314_windows.go.txt | 26b0091a2da2a304f83c82d847537702c0c674e5 | — | manter candidato: revisar integração |
| lab/bundle314_windows_test.go.txt | f44c84764d3355c069be30e84ac89cdeadb1eaf8 | — | manter candidato: revisar integração |
| lab/clam311_windows.go.txt | 2d22e70ce406b3455d65557fd688f023c95ec744 | — | manter candidato: revisar integração |
| lab/clam313.go.txt | 3b8870116af5221d96385057081533a8d9707071 | — | manter candidato: revisar integração |
| lab/clam313_test.go.txt | 16cc58e62c64b0fd080cd1b5ee0b2349938432bf | — | manter candidato: revisar integração |
| lab/classics03_windows.go.txt | 72ff37e650d883145e63f3b2a4058594629acc56 | — | manter candidato: revisar integração |
| lab/comparative_test.go.txt | ceb728166fe564a92d13da9dd3a0ffd393936872 | — | manter candidato: revisar integração |
| lab/evolution315_test.go.txt | baffec776e970b14be4bbd825720e52af6462527 | — | manter candidato: revisar integração |
| lab/expanded314_windows.go.txt | 0a469d391bbb91535a0fe011f7f72cf51573c22e | — | manter candidato: revisar integração |
| lab/family_core.py | be324978e43ad6570e94075aac37057cf7e4326c | — | manter candidato: revisar integração |
| lab/nova-sala/SOURCE_COMMIT.txt | 94f6ebac5073934155baad1708bc11844634dffe | — | manter candidato: revisar integração |
| lab/nova-sala/app.js | 09361633d80e41af0acd45883c51e9f0889f8ba5 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-1977.webp | b3c8be79eba927664fc7220289f6ab69819cda87 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-1983.webp | f94f5adf7361a4b74b2fd2b073b6e48393490c0e | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-1988.webp | 37306d87bf255b225f3740d496f67b0fe5b7268f | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-1990.webp | 0bf52062c5e657749237348045fc70c1f69770b3 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-1994.webp | f744252570809c3cde67152255898fcb19f20a79 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-1996.webp | 71f6d8d01a2967147475883e18ffa7c0e33b2187 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-2000.webp | 5d4217ec7d7e91d0202be1704f210b9853b6e587 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-2001.webp | 538e243b28a2a21a18b5128c4bb1df11c3eceb91 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-2006.webp | 7cb4a7f37ab77fc126cfcdeee4f6a271eec9d1c8 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-2013.webp | 5728a24a48d3e199cac9ba665bac04c4405b9e0a | — | manter candidato: revisar integração |
| lab/nova-sala/assets/console-2020.webp | a05e8a171c9597d85930963f15545360e70d6673 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/guide-robot.webp | 4d02e94914680139a7be3017f3ee274889f8d198 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/retro-pc.webp | a6b2a3e459ce67ba9b096cd4d79a5c2839ce5b86 | — | manter candidato: revisar integração |
| lab/nova-sala/assets/room-frontal.webp | 106a3671059eec9b28a79a15fce0bd83c91c1a2c | — | manter candidato: revisar integração |
| lab/nova-sala/catalog-data.js | d5fcc91dc1fb58cc8292fd7df4ad9a0b685239b8 | — | manter candidato: revisar integração |
| lab/nova-sala/catalog.json | 2a1dd23ee192e0ae3bb4ccff528f33841846f34d | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/README.md | f7deff1e704b1dbed4d82a812e588d87555c6ed0 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/002-zeus.jpg | cbbed20e749a9771d32cb9574c3a30b970a63ea7 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/003-atena.jpg | 6a7573955f88c73f40eb9b437835829994ae9437 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/004-poseidon.jpg | 095a5fae41556f0934f48d827e745c2664e4c8c1 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/005-afrodite.jpg | de710e82f938cd1101518b65c617edb25f5f18e8 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/006-hera.jpg | bd6d43a9f491d52b9b62278c8b3e677ace907d90 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/007-apolo.jpg | a3ff3b06410fcff761452e7eeefa623b6e41bf5c | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/008-artemis.jpg | 3983f8b53c21f2db955d0dcd74dc74872bd5a24a | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/009-ares.jpg | ab30f062a479f24b2441abaf8d61bd64fabb0888 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/010-hermes.jpg | c3a3c508cad79430f15aef64e90589da1e6788e2 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/011-hefesto.jpg | b99fe3fd624608933daa3a6707368d5e9fc2f8d7 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/012-demeter.jpg | 0204de9fafc1e78768a396cf146476edc89c61b3 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/art/013-dionisio.jpg | 490af6ea96e97205f6a549ac75b5bdf92908d4c6 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/catalog.js | a883adcebc32aa551ab4144121ea2abe428846d6 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/gallery.css | c71d3c2bf88d5529152e464e0d78dd45758129a1 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/gallery.js | f003efc0b618e60c220f1e04a76041776186ea6f | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/index.html | 52e1dce07a019aeaaae9ee5464904abbf574cf35 | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/smoke.cjs | 9be6c1e5628a2b397db523f20d47155d9451769c | — | manter candidato: revisar integração |
| lab/nova-sala/gallery/test_browser.py | ed14ad313d554563850a62f3b7d21377aedd686b | — | manter candidato: revisar integração |
| lab/nova-sala/game-facts.js | da78e8ca01a3b80041dac4cc289a006a037d1a64 | — | manter candidato: revisar integração |
| lab/nova-sala/history-data.js | dbb80aff682d743df5a26e873cd71cb3623ecfbb | — | manter candidato: revisar integração |
| lab/nova-sala/history-translations.js | 42df03860823402b90b16bd4f7e7d4c48db0348b | — | manter candidato: revisar integração |
| lab/nova-sala/index.html | ecebb70af9fd6ec9e71828252e93e3fc62603f04 | — | manter candidato: revisar integração |
| lab/nova-sala/localization.js | a4c9c9a0eea09a352b182dee6605b8bc39008f9c | — | manter candidato: revisar integração |
| lab/nova-sala/lounge-interior.webp | b20f180089524f5892f782b15d7c53b4e18c845e | — | manter candidato: revisar integração |
| lab/nova-sala/lounge.css | 4ccaf86e2c1cfa32244ada5a1dee6898c33f4f60 | — | manter candidato: revisar integração |
| lab/nova-sala/manifest.json | 4dfb36604ac0daf8b2b0b58edd0b348e8a93ff15 | — | manter candidato: revisar integração |
| lab/nova-sala/room.css | c963b11291b0bb648d182f7c037bfa70e47cc9c7 | — | manter candidato: revisar integração |
| lab/nova-sala/style.css | a27e07aa369cc70ea21df0c4494266e638593889 | — | manter candidato: revisar integração |
| lab/nova-sala/tunnel-data.js | c59a69416c3e954a03783c1be81ef8d53c0c8dfe | — | manter candidato: revisar integração |
| lab/nova-sala/tunnel-focus.test.cjs | a214025215333e94cf1bf93b753a81af5cca384c | — | manter candidato: revisar integração |
| lab/nova-sala/tunnel.css | 10d6c1f379df3db0d924ed7bf43ba7fa9337fce4 | — | manter candidato: revisar integração |
| lab/nova-sala/tunnel.js | cc6c7ad8f007bba02d5c0882e97cd85e6e617260 | — | manter candidato: revisar integração |
| lab/optional_signatures315_windows.go.txt | c042fae44fb2bce1a43f242a52541446ddb1137d | — | manter candidato: revisar integração |
| lab/optional_signatures315_windows_test.go.txt | 7f41db8335df1ddde55951152bfbc255d8187cfd | — | manter candidato: revisar integração |
| lab/parallel314_windows.go.txt | bd6f266ffe60c74c4621b99d4a44dcc624a23367 | — | manter candidato: revisar integração |
| lab/prepare_classics03.py | d533fc90381b0d3573e886a8865052da29be8d62 | — | manter candidato: revisar integração |
| lab/public_ioc_2026-11-25.sha256 | 2fdaafd5349271c48a2522156440b7e3cec43303 | — | manter candidato: revisar integração |
| lab/public_ioc_test.go.txt | 5a8edb1b0174a0ee03fe8987b9528ab9b9b6de76 | — | manter candidato: revisar integração |
| lab/resident_integration_test.go.txt | cdfca19a906975bb710620d923a0a22fdeb3a773 | — | manter candidato: revisar integração |
| lab/room-host/ClassicsRoom.csproj | 48044146be722d9e9e919ab0384a38f0c3609461 | — | manter candidato: revisar integração |
| lab/room-host/Program.cs | 4adf9e2965f71380357a8b7bf4050241b76e271c | — | manter candidato: revisar integração |
| lab/room-host/README.md | b5f8c321877acf7bafa97d34b8c84d4ed06c9fdd | — | manter candidato: revisar integração |
| lab/room-tests/browser.cjs | ab2cad58e26d02d11c8f98e258df8c16fc275ffe | — | manter candidato: revisar integração |
| lab/room-tests/smoke.cjs | 6b5affc40786f2230015829f477cc0316c67e22f | — | manter candidato: revisar integração |
| lab/scanner_core.py | dd23038673e8ae6a5fcf81cba034f604b1d2f648 | — | manter candidato: revisar integração |
| lab/scanner_ui_preserved03.py | c9cf0b364093bb252e74c193639cc2116dae3163 | — | manter candidato: revisar integração |
| lab/signature312_windows.go.txt | a5949414bd6d303b6f22e86d409049b9a87069cd | — | manter candidato: revisar integração |
| lab/test_diagnosis.js | 91d31a6551827a33cfaf150826766485b322b721 | — | manter candidato: revisar integração |
| lab/test_report_anchor315.py | 18242f1e8fbdc6d3b4750847be97fab6a3a2608f | — | manter candidato: revisar integração |
| lab/test_report_copy315.js | 3440721eec968e404de7682a6703da2c5b22a74a | — | manter candidato: revisar integração |
| lab/test_technical_diagnosis.js | 423743b1db5a3d5fb53468f2a330176dfba6a407 | — | manter candidato: revisar integração |
| lab/titanium314.css | ab6c4546f956050ec4b72935f2bed216d751b311 | — | manter candidato: revisar integração |
| labcheck/check.go | b697a6dad2848a594317d37284cd74c382a37e7d | b697a6dad2848a594317d37284cd74c382a37e7d | manter idêntico |
| labcheck/check_test.go | 295224500c504bd7d387b4b675814d3f9df90fa9 | 295224500c504bd7d387b4b675814d3f9df90fa9 | manter idêntico |
| language_windows.go | f09fafd713651f31d53d0018d0d28233f2caadc2 | f09fafd713651f31d53d0018d0d28233f2caadc2 | manter idêntico |
| language_windows_test.go | 6eba5d2a47789fafc9f1365fb436d435af40e766 | 6eba5d2a47789fafc9f1365fb436d435af40e766 | manter idêntico |
| live_report309.go | 942be87b9cc67de3b0508b93da107170d578e9cb | — | manter candidato: revisar integração |
| live_report309_test.go | c2981a83a8df8a4cd77c41256e866a0a22a9afa1 | — | manter candidato: revisar integração |
| locales/ui.tsv | c9c5187b03de1fbccd6d0c4802a5448fbb353a55 | c9c5187b03de1fbccd6d0c4802a5448fbb353a55 | manter idêntico |
| main.go | 979d52c19b4dc5ddf379e9ad15273879340b639a | 979d52c19b4dc5ddf379e9ad15273879340b639a | manter idêntico |
| maintenance310_windows.go | 16200f5e6167618119715f4bd28f50ad52297124 | — | manter candidato: revisar integração |
| maintenance310_windows_test.go | 057bb1fa876dd8f51a20e67eca2a7dfa1aafd55b | — | manter candidato: revisar integração |
| nativeamsi/scan_integration_windows_test.go | 91811394785f5388758d2294af8801d8cf28cb7a | — | manter candidato: revisar integração |
| nativeamsi/scan_windows.go | 34335d8cf412d427c562e4d9bb0af8f44b19d513 | — | manter candidato: revisar integração |
| nativeamsi/scan_windows_test.go | 07d48dc859db5cc9c7063b60bd3596e417d11574 | — | manter candidato: revisar integração |
| ops/Observe-Zeuvoryx.ps1 | 2b926604701b46b4372ca02ded6b551c45c9d66e | — | manter candidato: revisar integração |
| optimization310_windows.go | 8f47e87096b688c5da06ad96c225c4e0bb3352e5 | — | manter candidato: revisar integração |
| optimization310_windows_test.go | 0691c097e3c4c6402a5ec3e24631dbcfb8c90046 | — | manter candidato: revisar integração |
| pe.go | 4747a5fa134157970829b822c33d8397262cfa8c | 13dd597cbcf5e896d6e3feec88dab1947511c773 | conflito: revisar conteúdo e precedência |
| performance308_windows.go | 8f3ff712f546428dcb8778b540653c682be090b1 | — | manter candidato: revisar integração |
| performance308_windows_test.go | e0e5bd4dfc8b6349385f66b06c3532dbd3f79970 | — | manter candidato: revisar integração |
| prepare_ai_activity308.py | 61a29518e2c05fccd6195f5af4d5b24ff88af672 | — | manter candidato: revisar integração |
| prepare_app_update.py | 89aba654ad77c842c1217ef919c4e674684a1710 | b18af77e86f6992129be26893b5443bf6391884e | conflito: revisar conteúdo e precedência |
| prepare_audit305.py | de252e5232a7468fb10f9d01d72a0915674e770f | 208a27fabb23c7e3ec5e7a8ba20f2ade00f641e0 | conflito: revisar conteúdo e precedência |
| prepare_bundle314.py | 5c8d12ee7dae2bba689e618172f88abad7e6b5a0 | — | manter candidato: revisar integração |
| prepare_expanded314.py | 5784a7a6018ee40a86a342e9ae32be060f02736b | — | manter candidato: revisar integração |
| prepare_feedback310.py | 8b715b49338ca35c27a3132e2e3e34667e27aa0d | — | manter candidato: revisar integração |
| prepare_globalintel.py | bf8594567e292d82c581e2ec64ef68862e1f30b1 | 0cd617e1e224d6c026083c051348929f39968b12 | conflito: revisar conteúdo e precedência |
| prepare_help.py | 5a665c1b3375fa48f4b1f91263a517d5840ab5fb | — | manter candidato: revisar integração |
| prepare_integrated312.py | 056e241f7f38fdedab7128b2b88c2cfe613adb11 | — | manter candidato: revisar integração |
| prepare_live_report309.py | 05470eac2c8bdf1036c46582ba33e9d2e1348005 | — | manter candidato: revisar integração |
| prepare_olympus_silver.py | 176af6e9ba2b676b111f101e05cf5eefa04388ab | 92d230d2708ef21688465544cd37e9e698d71660 | conflito: revisar conteúdo e precedência |
| prepare_optimization310.py | 3508b2de3344353c965e3af412453f7883913309 | — | manter candidato: revisar integração |
| prepare_parallel314.py | 0f7594dd6caa5f5490768a7a664843aab2154ffe | — | manter candidato: revisar integração |
| prepare_performance308.py | 87ca40aa2a647e143055d2488d93b6a8695c436d | — | manter candidato: revisar integração |
| prepare_release306.py | 8ce6998f9b104b6c9de35b69b93c7d25641c5e37 | — | manter candidato: revisar integração |
| prepare_remediation313.py | 67e1595a8ac48f1efc44fa39c408dd65226d83d4 | — | manter candidato: revisar integração |
| prepare_reports315.py | 73e35bcbc0cdbed10fe2b5680d426423cbcf0bc6 | — | manter candidato: revisar integração |
| prepare_scan_power.py | 06f544c7a00ef32ed902233ce7f9434075a8ddee | — | manter candidato: revisar integração |
| prepare_seed_coverage.py | 42b27d659f565675c330131bbbd49800a4421451 | — | manter candidato: revisar integração |
| prepare_signature311.py | 782e52010669ceb77d1768fd6734c270bc4e8d60 | — | manter candidato: revisar integração |
| prepare_titanium314.py | 9757d3ebd102a00017506527b39b9294a5404677 | — | manter candidato: revisar integração |
| prepare_version315.py | 22a452d2716e1b92fda0660fb6732b1f701b1e37 | — | manter candidato: revisar integração |
| qa/arcade/3.0.19-browser-offline.json | 4be03ee981148883f007c0d3e8a6374b8531acd5 | — | manter candidato: revisar integração |
| qa/scanner_quality_test.go.txt | 2d938373f50e59070e3a42bdce19ab66e5cc7f57 | 2d938373f50e59070e3a42bdce19ab66e5cc7f57 | manter idêntico |
| qa/security-center/3.0.18-defender-contracts.json | 67cde46cc8440d99ae29688cfd6271d77bf7433f | — | manter candidato: revisar integração |
| qa/security-center/3.0.18-ui-regression-local.json | 6499a9112e4b7c3aed57c47f06c32c9e4e9a850d | — | manter candidato: revisar integração |
| qa/security-center/test_contracts.ps1 | 4c5a498701c5acd4da589018f39994042dd78329 | — | manter candidato: revisar integração |
| qa/stress_native_test.go.txt | f2a6e82a7c4037bff8e0be30074710c6b690a4d4 | f2a6e82a7c4037bff8e0be30074710c6b690a4d4 | manter idêntico |
| qa/stress_scanner_test.go.txt | 96a439ea890d6965b33021401af6573157fdea5f | 96a439ea890d6965b33021401af6573157fdea5f | manter idêntico |
| quarantine.go | 6a21fbb628c9ec54bff75feba4dcc91a947bf051 | fdd74f624d6e9d826268c63d814c4a30817bee07 | conflito: revisar conteúdo e precedência |
| releaseguard/verify.go | 098c37635c3c48fb21ec15e6c6b164c8b55fc42e | 098c37635c3c48fb21ec15e6c6b164c8b55fc42e | manter idêntico |
| releaseguard/verify_test.go | f40194210858d7aad2540c08b09d977458eb41f4 | f40194210858d7aad2540c08b09d977458eb41f4 | manter idêntico |
| remediation/policy.go | df8a3cf19d6df2151de6ade762e885ade5552453 | df8a3cf19d6df2151de6ade762e885ade5552453 | manter idêntico |
| remediation/policy_test.go | 1cc571e1e868329eb8b8b9976e9439249aba6f9f | 1cc571e1e868329eb8b8b9976e9439249aba6f9f | manter idêntico |
| remediation/stress20_test.go | 710619f08304b062fe31694fde2a9c9770dcd767 | 710619f08304b062fe31694fde2a9c9770dcd767 | manter idêntico |
| report_anchor315.py | 8a88969edd3142cbbf9184147faa02c13dadc641 | — | manter candidato: revisar integração |
| reportfile315.go | 4514769f39274995ae88dda07bb9e86a5fbd1111 | — | manter candidato: revisar integração |
| reportfile315_test.go | 364648cc474c208261eec8fcdb37d1027cb2950d | — | manter candidato: revisar integração |
| reporttransfer315_windows.go | 6090dd5cfb19d9c51b41e0f1a21403e296b2985f | — | manter candidato: revisar integração |
| research/ember_benchmark.py | 193552baf5fdfdb8ab1f46cbd42681753e9978f1 | 193552baf5fdfdb8ab1f46cbd42681753e9978f1 | manter idêntico |
| research/test_ember_benchmark.py | e36c09b24daa13dcb367c70db99260694172b276 | e36c09b24daa13dcb367c70db99260694172b276 | manter idêntico |
| scan306_windows_test.go | d8968fcfddcf8b2e007d4b46715ba5cd43b5ea7a | — | manter candidato: revisar integração |
| scan_power_windows.go | 8a97a897d058c83342d23ca6e0515335e2dcbffc | — | manter candidato: revisar integração |
| scan_power_windows_test.go | 5a6372145facfab19a96e1a20e3ebeee5f686c43 | — | manter candidato: revisar integração |
| scanner.go | a6541b87ad948f8a44d4702bd93253f9b21b87f3 | afa3b3af6ce30cb4bd99040911485e2d55dcb43a | conflito: revisar conteúdo e precedência |
| scanner_test.go | b7c888c1d33629f12e7ce2d764f1151593600564 | 6e6c0007fe41124fa695ce10fb1b555d5bc1051d | conflito: revisar conteúdo e precedência |
| scanplan/current.go | 857f4c2df58edeef0f6f0935c51d1cf96f9a0729 | — | manter candidato: revisar integração |
| scanplan/memory_other.go | 4b0d84a09a0e3aeacc1bda15eded7f6487371f74 | — | manter candidato: revisar integração |
| scanplan/memory_windows.go | b16028ff061c0f9161b52c279ec60ef459b59a5d | — | manter candidato: revisar integração |
| scanplan/policy.go | b428f462489f0edb619407e31676444551564516 | — | manter candidato: revisar integração |
| scanplan/policy_test.go | a6b30b84f0e6e4c1336a88ab82d90667c5e6008b | — | manter candidato: revisar integração |
| scanretry/open.go | 11b07bcb7630b8691d1287a71e503f9202a93418 | — | manter candidato: revisar integração |
| scanretry/open_test.go | 5ceadfa6b5ede8ae53ce7d623dd91f04976d3eb4 | — | manter candidato: revisar integração |
| scanretry/open_windows_test.go | a800d7bf41de0b3b98f93729eac9e469f064a1e1 | — | manter candidato: revisar integração |
| scopeprogress/await.go | d54c1d38bce663879c7cf11ca9248621bd400dcf | — | manter candidato: revisar integração |
| scopeprogress/await_test.go | 61f54e977952dee8b04adb871a5f164c5557e61f | — | manter candidato: revisar integração |
| scopeprogress/inventory.go | 4945e67126ea9f9bf03992086d8b3df1a80d2bae | — | manter candidato: revisar integração |
| scopeprogress/inventory_test.go | 1ad61ea6d5c2cba2eb3957ae2a3d22a2269b4d31 | — | manter candidato: revisar integração |
| scopeprogress/shutdown_test.go | ac4f412e1cc0fcbf180cb55144d25bbfb2aaf7fd | — | manter candidato: revisar integração |
| scriptguard/text.go | b21c54076faf949a0f00a9c415cfab46aef1d1b3 | — | manter candidato: revisar integração |
| scriptguard/text_test.go | 2e55b29856aa78cab78075f104442bbdc4ef9970 | — | manter candidato: revisar integração |
| setup309.iss | a6698b9dc87c81e0baa70f1f7635c899427fe183 | — | manter candidato: revisar integração |
| signatureav/activity.go | 0a679cf773963b2368f0233ba7b5331bfcde7895 | — | manter candidato: revisar integração |
| signatureav/activity_test.go | b8e08d7b7d06a8fb982d7a25e51a21f0933270d4 | — | manter candidato: revisar integração |
| signatureav/diagnostic_test.go | 251b0d07af714b9abb575724ffdf141391a0546d | — | manter candidato: revisar integração |
| signatureav/observer314.go | b9df846df1edf7721a9cb67ff6938d705c3c2e7a | — | manter candidato: revisar integração |
| signatureav/observer314_test.go | 205969231fb156200e2d2e3cac07041206a9d1b5 | — | manter candidato: revisar integração |
| signatureav/process_other.go | 9afa0e7f5da50b9b070364d9ad606872e074ca71 | — | manter candidato: revisar integração |
| signatureav/process_windows.go | 5297e5d555e5752e2453e562a4fc372e20714b6a | — | manter candidato: revisar integração |
| signatureav/process_windows_test.go | c9ab099b99ede419217eee4dd9ec2647ab4ecd12 | — | manter candidato: revisar integração |
| signatureav/scan.go | 31b018de871615083ea7f0c6ea6661ae7add972b | — | manter candidato: revisar integração |
| signatureav/scan_test.go | 6c0524f36ac9e5808bb7f17d8be24cbb86dbd1ac | — | manter candidato: revisar integração |
| signatures.sha256 | 73d4317954e7df9f6d79d2ae56ea0e407b5cfe90 | 73d4317954e7df9f6d79d2ae56ea0e407b5cfe90 | manter idêntico |
| single_instance309_windows.go | 8b630c60ce48651c812aaf311efe1ddfd7d11511 | — | manter candidato: revisar integração |
| single_instance309_windows_test.go | c15d5c94d3bddc4804e5d9fe9543be0278612d93 | — | manter candidato: revisar integração |
| stability_windows.go | b74df4c9eb0b70b25a352b27b5ddaa55ce8d34b1 | — | manter candidato: revisar integração |
| stability_windows_test.go | 36e270fbe710a6730875673fd51f8032c0c1136b | — | manter candidato: revisar integração |
| support/PUBLICACAO.md | — | 16da413002f6bbb1405c5fe1b5ce64264b0e5c48 | recuperar seletivo: revisão necessária |
| support/README.md | — | d49917d96acd6ac3b3b6e75f88a6a163dd5ee22f | recuperar seletivo: revisão necessária |
| support/en.md | — | 527d9056076aeb53705d81f74f6b7f0f1758f25e | recuperar seletivo: revisão necessária |
| support/es.md | — | 941c771917f41c2369eaf93cff46aefa5a3fa2e3 | recuperar seletivo: revisão necessária |
| support/ja.md | — | 46633127b66197c0eb1a7c28857326ec6c9f49a8 | recuperar seletivo: revisão necessária |
| support/pt-br.md | — | ed0f8418cce438cfa6b96ca193f196c18e5e2bcc | recuperar seletivo: revisão necessária |
| test_310_metrics.js | de435698f98c5716d912978511184a2c9a99538c | — | manter candidato: revisar integração |
| test_layer_status308.js | c606a17123344b2251043fe92bf7c3207c3409c5 | — | manter candidato: revisar integração |
| ui.go | ead67826444145004e52229a3f51e7bf05c2e66b | ead67826444145004e52229a3f51e7bf05c2e66b | manter idêntico |
| updater/check.go | 542e60e1d4fef4cc3cff05f85e9ec8a90642b015 | 7430d4703490f1b68e7a6d6491481f5cf2e9d87a | conflito: revisar conteúdo e precedência |
| updater/check_test.go | b2050f8c124e33a7833ab075f18fe406aabb8faf | 762adcccf14cb1bf4fd00b3aa7b16ad2a38284da | conflito: revisar conteúdo e precedência |
| updater/install_windows.go | d501bfd07086ebe540cf8e49a824ec019a0b16bb | d501bfd07086ebe540cf8e49a824ec019a0b16bb | manter idêntico |
| updater/secure.go | 708cd314abf76a27b01337a8f56b89945a55172b | 708cd314abf76a27b01337a8f56b89945a55172b | manter idêntico |
| updater/secure_test.go | aa39951ded11372d441586ffea049ca01d86297e | 9f6138d2bdbcd3310f0fb32bfa25afb5e8dc5a94 | conflito: revisar conteúdo e precedência |
| updater/stress20_test.go | 21f7c8fc520c1eb0f10898f7a50326d2ec9e576a | 21f7c8fc520c1eb0f10898f7a50326d2ec9e576a | manter idêntico |
| z310_metrics.js | b46267b9a21f283998471a2ed9fdcc8614d49ab6 | — | manter candidato: revisar integração |
| zeuvoryx_adaptive.py | 987afeeb0bedec480861c942066e56adef7fd9d5 | b93600ac178ab924f58dfff56e767a40d70182d6 | conflito: revisar conteúdo e precedência |
| zeuvoryx_brand.jpg | 4eedd89bc02666afd1f60345b5cb89adc98baf76 | 4eedd89bc02666afd1f60345b5cb89adc98baf76 | manter idêntico |
| zeuvoryx_brand_assets.py | 5ea43404ab72a0d539e8de1fffca93dc450873b6 | 5ea43404ab72a0d539e8de1fffca93dc450873b6 | manter idêntico |
| zeuvoryx_capa_4k.jpg | a2a95d604636f76bdcaf98c7df3ea3d8b27bdd29 | a2a95d604636f76bdcaf98c7df3ea3d8b27bdd29 | manter idêntico |
| zeuvoryx_i18n.py | ea5718f5a45d219ef76aa4bbcdce5b6965427335 | ea5718f5a45d219ef76aa4bbcdce5b6965427335 | manter idêntico |
| zeuvoryx_lab303.py | 3bdaff80d7a76d7f381725440923551f8c01fd3b | 3bdaff80d7a76d7f381725440923551f8c01fd3b | manter idêntico |
| zeuvoryx_painel_4k.jpg | a6ca82a9672cec5f2f1ea87605641a34774632a9 | a6ca82a9672cec5f2f1ea87605641a34774632a9 | manter idêntico |
| zeuvoryx_upgrade.py | f7f1b87da8fd01715c4d59c8fdeadffc88046b18 | 08c165ffa021b6e5c7b70e802d37964194174cd7 | conflito: revisar conteúdo e precedência |
| zip_test.go | b2ce45450214706de77fbe1c8057b7770cd7062d | e399aa0a3410083cf7e72084eb273d2b19efe717 | conflito: revisar conteúdo e precedência |

## Mapa 183 IDs
Vínculos candidatos por título e presença literal na árvore, não inspeção semântica nem prova de execução. U explícito em todos os resultados atuais.
| ID | Requisito | Arquivo/teste candidato | Estado |
|---|---|---|---|
| CRONO-001 | Recuperar matriz mestre e índice; rastrear IDs | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-002 | Vincular fonte, commit, run, artefato e instalado; provar cadeia | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-003 | Separar CI isolado, integrado e físico; evidência por aprovação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-004 | Reconciliar árvores seletivamente; provar paridade | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-005 | Preservar artefatos e hashes; testar recuperação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-006 | Substituir jogos próprios por Classics externo; nenhum jogo próprio ativo | lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| CRONO-007 | Scanner complementar; sem driver residente próprio | build48_windows_test.go; engine/scan308_test.go | U — implementação/aceite não verificados |
| CRONO-008 | Sincronizar metadados; verificar pacote e instalado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-009 | Limpeza com mapa de dependências; nenhuma correção perdida | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-010 | Preservar gates; reabrir só por regressão | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-011 | Incorporar REQ-044/045 e posteriores; nenhum requisito omitido | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CRONO-012 | Reconciliar build físico, EXE, instalador e manifesto SHA256 | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| DET-001 | Precedência de decisões posteriores | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-002 | Classics externo substitui Arcade próprio | lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| DET-003 | Scanner complementar substitui residente próprio | build48_windows_test.go; engine/scan308_test.go | U — implementação/aceite não verificados |
| DET-004 | Produto integrado com isolamento interno | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-005 | Zeus determinístico offline | assistant_lab/core.cjs; assistant_lab/core.test.cjs; locales/ui.tsv | U — implementação/aceite não verificados |
| DET-006 | Voz adaptativa obrigatória | assistant_lab/zeus_audio_windows.go.txt; assistant_lab/companion.test.cjs | U — implementação/aceite não verificados |
| DET-007 | Perfis RAM 4/8/16 GB | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-008 | Pesquisa online gratuita complementar | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-009 | Preservar 12 imagens originais | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-010 | Distribuição por canal oficial verificável | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-011 | Privacidade e troca de perfil Zeus | assistant_lab/core.cjs; assistant_lab/core.test.cjs; locales/ui.tsv | U — implementação/aceite não verificados |
| DET-012 | Recuperar gates REQ-044/045 | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-013 | Limpeza condicionada a dependências | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-014 | Recuperar REQ-026..041/043 individualmente | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-015 | Preservar autoria e identidade | U — sem vínculo identificado | U — implementação/aceite não verificados |
| DET-016 | Separar homologação, compilação e implementação | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| SCAN-001 | Build48 QuickControlled/CancelActual/QuarantineRoundTrip | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| SCAN-002 | PR2 archive e concorrência | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-003 | PR3 proveniência | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-004 | Cobertura inventário | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-005 | Threats null | engine_receipts.go; engine_receipts_test.go | U — implementação/aceite não verificados |
| SCAN-006 | ClamAV pending | lab/clam313.go.txt; lab/clam313_test.go.txt | U — implementação/aceite não verificados |
| SCAN-007 | Defender 1116/1117 | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-008 | Quarentena | build48_windows_test.go; engine/scan308_test.go | U — implementação/aceite não verificados |
| SCAN-009 | Cancelamento | build48_windows_test.go; engine/scan308_test.go | U — implementação/aceite não verificados |
| SCAN-010 | Isolamento auxiliares | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-011 | Bloqueados/longos/Unicode | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-012 | Compactado/corrompido | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-013 | Memória/concorrência | U — sem vínculo identificado | U — implementação/aceite não verificados |
| SCAN-014 | Relatórios por motor | engine_receipts.go; engine_receipts_test.go | U — implementação/aceite não verificados |
| ZEUS-001 | P0.1 ferramentas | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-002 | Multi-intenção | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-003 | Validador anti-invenção | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-004 | Perfis RAM | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-005 | Qwen e runtime | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-006 | Voz original A1 | assistant_lab/zeus_audio_windows.go.txt; assistant_lab/companion.test.cjs | U — implementação/aceite não verificados |
| ZEUS-007 | Voz PT/EN/ES | assistant_lab/zeus_audio_windows.go.txt; assistant_lab/companion.test.cjs | U — implementação/aceite não verificados |
| ZEUS-008 | Vosk/SAPI/Piper | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-009 | Microfone | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-010 | Memória e perfil | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-011 | Privacidade e troca | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-012 | Online gratuito | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-013 | Offline primeiro | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-014 | Falhas LLM/voz/WebView2 | assistant_lab/zeus_audio_windows.go.txt; assistant_lab/companion.test.cjs | U — implementação/aceite não verificados |
| ZEUS-015 | Ações sensíveis | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ZEUS-016 | Guia e alertas | assistant_lab/guide.js; assistant_lab/guide.test.cjs | U — implementação/aceite não verificados |
| CLASS-001 | Sala frontal dia/noite | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-002 | Consoles e TV por época | lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| CLASS-003 | Catálogo 100 | lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| CLASS-004 | Links compartilhados | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-005 | Pesquisa filtros favoritos paginação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-006 | YouTube Play Next | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-007 | Um vídeo tela cheia retorno | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-008 | Foco saída Steam Battle.net | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-009 | Voz repetição órfãos | assistant_lab/zeus_audio_windows.go.txt; assistant_lab/companion.test.cjs | U — implementação/aceite não verificados |
| CLASS-010 | Zeus humanoide historiador | assistant_lab/core.cjs; assistant_lab/core.test.cjs; locales/ui.tsv | U — implementação/aceite não verificados |
| CLASS-011 | Offline e isolamento | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-012 | Galeria 12 originais | lab/nova-sala/gallery/catalog.js; lab/nova-sala/gallery/smoke.cjs | U — implementação/aceite não verificados |
| CLASS-013 | Galeria catálogo ampliar salvar | lab/nova-sala/gallery/catalog.js; lab/nova-sala/gallery/smoke.cjs; lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| CLASS-014 | Protetor tela e expansão | U — sem vínculo identificado | U — implementação/aceite não verificados |
| CLASS-015 | Licenças e exclusões | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-001 | Guia REQ-045 | assistant_lab/guide.js; assistant_lab/guide.test.cjs | U — implementação/aceite não verificados |
| UI-002 | Central Segurança métricas reais | assistant_lab/core.cjs; assistant_lab/core.test.cjs; locales/ui.tsv | U — implementação/aceite não verificados |
| UI-003 | Central Segurança permissões | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-004 | Controle familiar privacidade | lab/family_core.py; familygate/policy_test.go | U — implementação/aceite não verificados |
| UI-005 | Controle familiar autorização | lab/family_core.py; familygate/policy_test.go | U — implementação/aceite não verificados |
| UI-006 | Ícone oficial e arte original | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-007 | Ícone EXE e instalador | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-008 | Ícone atalho janela tarefa Iniciar | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-009 | VERSIONINFO | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-010 | Manifesto Windows | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-011 | AppUserModelID e cache | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-012 | i18n PT/EN/ES | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-013 | Identidade e autoria | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-014 | Acessibilidade e foco | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-015 | Tela cheia e retorno | U — sem vínculo identificado | U — implementação/aceite não verificados |
| UI-016 | Instância única | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-001 | Recursos Win32 e VERSIONINFO | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-002 | Manifesto Win32 | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-003 | WebView2 recuperação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-004 | WebView2 encerramento | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-005 | Defender 1116/1117 | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-006 | ASR | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-007 | SmartScreen reputação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-008 | Authenticode SignTool timestamp | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-009 | MSI identidade | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-010 | MSIX identidade | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-011 | Privilégio mínimo | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-012 | Job Objects | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-013 | WER | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-014 | ETW | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-015 | Central Segurança Windows | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-016 | Bearfoos A/B | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-017 | WDSI submissão | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-018 | Erro 225 | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-019 | PowerShell e comando codificado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| MS-020 | Proteções e distribuição limpa | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-001 | Toolchain Go | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| ARCH-002 | Flags e build | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| ARCH-003 | Dependências e SBOM | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-004 | Isolamento scanner | build48_windows_test.go; engine/scan308_test.go | U — implementação/aceite não verificados |
| ARCH-005 | WebView2 ciclo de vida | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-006 | Processos e Job Objects | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-007 | Concorrência e filas | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-008 | Orçamento global memória | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-009 | Perfil 4GB ECO | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-010 | Perfil 8GB Equilíbrio | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-011 | Perfil 16GB+ Completo | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-012 | CPU e RAM repouso/scan | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-013 | Abertura e fechamento | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-014 | Cancelamento e latência UI | build48_windows_test.go; engine/scan308_test.go | U — implementação/aceite não verificados |
| ARCH-015 | Handles threads processos | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-016 | IO e rede | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-017 | Histórico 3.0.5 queda 24s | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-018 | Histórico pós IA/Classics | lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| ARCH-019 | Matriz isolamento incremental | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-020 | Método e hardware | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ARCH-021 | Gates e regressão | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-001 | Cadeia autenticada | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-002 | Triggers e workflow | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| BUILD-003 | Go toolchain e flags | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| BUILD-004 | SBOM e dependências | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-005 | Manifesto e gate de presença | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-006 | Scanner Build48 | build48_windows_test.go; engine/scan308_test.go; go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| BUILD-007 | Zeus núcleo | assistant_lab/core.cjs; assistant_lab/core.test.cjs; locales/ui.tsv | U — implementação/aceite não verificados |
| BUILD-008 | Modelo por perfil | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-009 | Voz e áudio A1 | assistant_lab/zeus_audio_windows.go.txt; assistant_lab/companion.test.cjs | U — implementação/aceite não verificados |
| BUILD-010 | Guia REQ-045 | assistant_lab/guide.js; assistant_lab/guide.test.cjs | U — implementação/aceite não verificados |
| BUILD-011 | Classics catálogo e consoles | lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| BUILD-012 | Humanoide Zeus | assistant_lab/core.cjs; assistant_lab/core.test.cjs; locales/ui.tsv | U — implementação/aceite não verificados |
| BUILD-013 | Galeria 12 originais | lab/nova-sala/gallery/catalog.js; lab/nova-sala/gallery/smoke.cjs | U — implementação/aceite não verificados |
| BUILD-014 | Controle familiar | lab/family_core.py; familygate/policy_test.go | U — implementação/aceite não verificados |
| BUILD-015 | Ícones VERSIONINFO manifesto | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-016 | PT/EN/ES | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-017 | ClamAV | lab/clam313.go.txt; lab/clam313_test.go.txt | U — implementação/aceite não verificados |
| BUILD-018 | Instalação e reinstalação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-019 | Atualização e desinstalação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-020 | Instância única | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-021 | Assinatura e liberação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-022 | Artefatos e expiração | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-023 | Regressão PR2/PR3 | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-024 | Divergência árvores 506/224 | U — sem vínculo identificado | U — implementação/aceite não verificados |
| BUILD-025 | Gate regressão integrada | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-001 | REQ-026 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-002 | REQ-027 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-003 | REQ-028 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-004 | REQ-029 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-005 | REQ-030 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-006 | REQ-031 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-007 | REQ-032 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-008 | REQ-033 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-009 | REQ-034 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-010 | REQ-035 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-011 | REQ-036 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-012 | REQ-037 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-013 | REQ-038 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-014 | REQ-039 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-015 | REQ-040 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-016 | REQ-041 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-017 | REQ-043 recuperado | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-018 | Árvores 506/224 e patches | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-019 | Toolchain e versões | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |
| ADV-020 | Defender 23/12 e Bearfoos | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-021 | ClamAV pending e threats null | lab/clam313.go.txt; lab/clam313_test.go.txt; engine_receipts.go; engine_receipts_test.go | U — implementação/aceite não verificados |
| ADV-022 | Zeus idioma e voz | assistant_lab/zeus_audio_windows.go.txt; assistant_lab/companion.test.cjs; assistant_lab/core.cjs; assistant_lab/core.test.cjs; locales/ui.tsv | U — implementação/aceite não verificados |
| ADV-023 | Classics links e identidade | lab/nova-sala/catalog.json; lab/nova-sala/app.js; lab/room-tests/smoke.cjs | U — implementação/aceite não verificados |
| ADV-024 | Precedência e exclusões | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-025 | Lacunas adicionais matriz mestre | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-026 | Evidência e classificação | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-027 | Travamentos e isolamento | U — sem vínculo identificado | U — implementação/aceite não verificados |
| ADV-028 | Gate pré-build e homologação | go.mod; .github/workflows/zeuvoryx-candidate-326.yml | U — implementação/aceite não verificados |

## Próxima ação e etapa 01
Antes de fechar 00: recuperar ZIP fonte e evidências da biblioteca, patch original 770b..., recalcular SHA256, comparar patch e fonte gerada, revisar conflitos por conteúdo e mapear lacunas U individualmente. Etapa 01 preparada mas bloqueada: após aceite 00 e autorização, criar branch funcional a partir da fonte autenticada, fixar toolchain oficial (workflow probe declara 1.24.13), dependências e flags, SBOM, manifesto independente e gate negativo; revisar diff sem build integrado. Nenhuma alteração MAIN, produto, proteção ou distribuição.
