# Rodada 5 — Classics e Galeria — 24/12/2026
Base bf633fe1a640174ece4e3872fde3bcd54adf59a4. Run 51325635156 69/69 suíte conjunta histórica; seis testes foco. Inspeção estática: catalog-data.js d5fcc91dc1fb58cc8292fd7df4ad9a0b685239b8; game-facts.js da78e8ca01a3b80041dac4cc289a006a037d1a64; tunnel-data.js c59a69416c3e954a03783c1be81ef8d53c0c8dfe; tunnel.js cc6c7ad8f007bba02d5c0882e97cd85e6e617260; room.css c963b11291b0bb648d182f7c037bfa70e47cc9c7; gallery/catalog.js a883adcebc32aa551ab4144121ea2abe428846d6. 100 jogos e fatos, 11 estações, 3 pares de prévias compartilhadas. Nenhuma nova execução de suíte ou prova física; links vivos e licenças U. Simulações conceituais não são prova física. Preservar 58 correções anteriores.

## Manifesto de blobs Git SHA-1 dos 12 JPEGs originais
Comparados diretamente em 3ac5b76e4e0645a7262603215e6f8e572b8c15a4 e base acima, todos iguais. SHA256 independente pendente.
- 002-zeus cbbed20e749a9771d32cb9574c3a30b970a63ea7
- 006-hera bd6d43a9f491d52b9b62278c8b3e677ace907d90
- 004-poseidon 095a5fae41556f0934f48d827e745c2664e4c8c1
- 003-atena 6a7573955f88c73f40eb9b437835829994ae9437
- 007-apolo a3ff3b06410fcff761452e7eeefa623b6e41bf5c
- 008-artemis 3983f8b53c21f2db955d0dcd74dc74872bd5a24a
- 005-afrodite de710e82f938cd1101518b65c617edb25f5f18e8
- 009-ares ab30f062a479f24b2441abaf8d61bd64fabb0888
- 010-hermes c3a3c508cad79430f15aef64e90589da1e6788e2
- 011-hefesto b99fe3fd624608933daa3a6707368d5e9fc2f8d7
- 012-demeter 0204de9fafc1e78768a396cf146476edc89c61b3
- 013-dionisio 490af6ea96e97205f6a549ac75b5bdf92908d4c6

| ID | Item | Classe | Correção cumulativa | Aceitação isolada | Aceitação física | Risco |
|---|---|---|---|---|---|---|
| CLASS-001 | Sala frontal dia/noite | V/I/A/P | Preservar room-frontal.webp, iluminação .night e identidade mitológica; validar composição 70/30, CSS 58% largura TV e 38% console não prova proporção | Layout, épocas, iluminação e responsividade | Aprovação visual no EXE | P1 |
| CLASS-002 | Consoles e TV por época | V/I/A/P/U | Preservar 11 estações Atari 1977 a PS5 2020; imagens atuais não comprovam modelos 3D; TV frontal e console correto | 11 estações, ativos e associação | Troca visual e desempenho no EXE | P1 |
| CLASS-003 | Catálogo 100 | V/I/T/A | Contagem estática 100 IDs/títulos únicos, 71 YouTube/29 Steam tipos de prévia, 100 fatos com ano/plataforma/fonte; preservar catálogo e distinguir acesso externo | Comparar catálogo original por ID/título/ano/plataforma/URL | Conferir acesso legítimo e conteúdo real | P1 |
| CLASS-004 | Links compartilhados | V/U/P | Street Fighter Alpha 2/Super Street Fighter II; Duke Nukem/Duke Nukem II; Heretic/Hexen compartilham prévia; confirmar coletânea ou corrigir link sem trocar título | Validar URL e correspondência, sem inventar | Conferir conteúdo dos três pares | P1 |
| CLASS-005 | Pesquisa filtros favoritos paginação | V/I/P | Preservar app.js, PAGE_SIZE=12, 9 páginas (8x12+4), persistência e isolamento por perfil | Pesquisa acentos, filtros, favoritos e contagem | Reabrir, trocar idioma/perfil | P1 |
| CLASS-006 | YouTube Play Next | V/I/P | Preservar navegação e links externos autorizados, não prometer jogo completo gratuito quando demo/shareware/pago | Seleção e ciclo, links válidos | Abrir vídeo e jogo externo por intenção | P1 |
| CLASS-007 | Um vídeo tela cheia retorno | V/I/T/A/P/U | Preservar exclusão mútua de iframes e não reiniciar automaticamente; tela cheia e retorno físico U | Contar iframes, transições e falha | Tela cheia/retorno sem duplicação | P0 |
| CLASS-008 | Foco saída Steam Battle.net | V/I/T/A/P | Preservar pauseForAway, remoção iframe, stop antes de saída externa; sem narração de fundo | Seis regressões tunnel-focus.test.cjs | Alternar foco, minimizar, abrir Steam/Battle.net, retornar | P0 |
| CLASS-009 | Voz repetição órfãos | V/I/T/A/P | Coordenar propriedade áudio Zeus/Classics, cancelar fila, evitar repetição e pausas indevidas; não matar processos alheios | Fila, interrupção e troca de sala | Ouvir voz e verificar encerramento sem órfãos próprios | P0 |
| CLASS-010 | Zeus humanoide historiador | V/I/A/P/U | Preservar rig HTML/CSS, 100 fichas; 3D real não comprovado; maior articulado e interativo sem inventar fatos | Animação, fichas PT/EN/ES e redução movimento | Aprovação visual/voz e consumo | P1 |
| CLASS-011 | Offline e isolamento | V/I/A/P/U | Catálogo local sem rede, aviso mídia externa indisponível, scanner independente | Rede indisponível e falha de mídia | Scan ativo com sala offline e falha WebView2 | P0 |
| CLASS-012 | Galeria 12 originais | H/V/I/A | 12 blobs idênticos entre 3ac5b76e4e0645a7262603215e6f8e572b8c15a4 e bf633fe1a640174ece4e3872fde3bcd54adf59a4; não recriar; SHA256 independente pendente | Manifesto JPEG, IDs e SHA256 | Conferir 12 imagens no pacote instalado | P0 |
| CLASS-013 | Galeria catálogo ampliar salvar | V/I/P | Preservar catálogo PT/EN/ES, diálogo ampliar/próxima/salvar JPEG local, CSP e ausência rede/polling | Smoke catálogo, JPEG e segurança caminho | Abrir ampliar salvar e conferir hash | P1 |
| CLASS-014 | Protetor tela e expansão | A/P/U | Papel de parede manual documentado não equivale protetor de tela; oferecer integração autorizada sem mudar Windows automaticamente; 88 futuras congeladas | Contador 12, extensão até 100 sem duplicar | Configuração voluntária e reversível | P1 |
| CLASS-015 | Licenças e exclusões | H/A/X/U/P | Sem ROM, DRM bypass, Godot, jogo próprio, ORION ativo; verificar licenças de imagens, modelos 3D, áudio, links e termos; metadados domínio público não bastam | Inventário ativos/licenças e ausência módulos excluídos | Pacote sem ativos não autorizados, acesso externo legítimo | P0 |
