# Auditoria integrada Gemini + Meta + ChatGPT — 2026-12-22

Status: plano técnico, não implementação nem homologação. Base de trabalho lab-assistant-3.0.26, versão 3.0.26 LAB; preservar lab-classics-04, main e artefato histórico 14960924262. Não iniciar build pesada, instalar Qwen ou publicar comercialmente.

## Evidência
Ambas as auditorias recebidas; nenhuma executou novos testes. Gemini termina truncado no parecer comercial. Consulta direta GitHub: runs 50965643943, 51072104413, 51092662733, 51096004408 com jobs success; 51072104413 inclui compilação EXE, host Classics, startup portátil e testes nativos. Não prova eficácia ou desempenho físico. README da branch confirma 3.0.26 LAB. assistant_lab/zeus_registry.json contém descrições null; assistant_lab/guide.js mantém TARGETS duplicado. assistant_lab/core.test.cjs já testa cancelamento distinto de conclusão, fontes distintas e ausência de evidência. Não reimplementar sem necessidade.

## Ordem de trabalho e gates
1. P0 inventário e reconciliação: fixar SHA de base, mapear arquivos gerados e fontes; registry único com descrições revisadas e validação de seletores; arquivos confirmados assistant_lab/zeus_registry.json, guide.js, guide.test.cjs. Gate: paridade de controles e testes de navegação, nenhum seletor arbitrário.
2. P0 scanner e orquestração: identificar fontes Go e scripts geradores antes de editar; cancelamento cooperativo, I/O bloqueante isolado quando necessário, limites de ZIP e concorrência, estados finais honestos, recursos adaptativos. Job Objects apenas em processos próprios, nunca controlar Defender. Gate: cancelamento medido, sem órfãos, cobertura parcial explícita, coexistência Defender ativo.
3. P0 quarentena: hash antes/depois, ACL, manifesto autenticado com chave protegida, journal e recuperação; não sobrescrever destino existente; rejeitar adulteração. Gate: round-trip, arquivo bloqueado, Unicode, caminho longo, disco cheio e falha entre etapas.
4. P0 IA: heurística explicável, score não é probabilidade, sem exclusão automática; dados externos não são comandos. Gate: falha de IA não afeta scanner, EICAR controlado e amostra benigna; zero FP somente como meta da amostra, não garantia universal.
5. P1 Zeus: memória SQLite opcional com consentimento e exclusão verificável, fonte única compartilhada com ORION, voz com fila, diagnóstico baseado em dados reais; guide.js e core.test.cjs como pontos confirmados, demais caminhos a identificar. Gate: corrupção, offline, exclusão, PT/EN/ES, resoluções e voz física.
6. P1 comercial: SBOM e licenças verificadas, Authenticode, atualização assinada e rollback, instalação/desinstalação, privacidade, EULA, canal de atendimento e reembolso; revisar README.md e inventariar demais arquivos. Gate: assinatura inválida rejeitada, recuperação e revisão jurídica. Preço R$29,90 hipótese apenas.
7. P1 testes físicos Windows 10/11 x64 com Defender ativo, 4/8/16/32 GB, HDD/SSD, 100k/500k/1M arquivos; medir tempo, CPU, RAM, cobertura, cancelamento e falhas. 1000 testes é meta de cobertura, não prova por contagem. Sem malware real neste plano.
8. P2 IA generativa opcional somente após autorização e medições; Classics isolada, um vídeo por vez, verificar direitos e links; manter 12 obras e não restaurar jogos antigos.

## Simulações analíticas ChatGPT (não executadas em Windows)
HDD: throughput limitado por I/O; aumentar workers pode piorar tempo e latência. Medir antes de ajustar. Cancelamento: contexto não interrompe necessariamente leitura bloqueante; distinguir confirmação de pedido e término real. Quarentena: hash sem autenticação não impede alteração conjunta de arquivo e manifesto; usar proteção de chave e recuperação transacional. Falha IA: desativar módulo e manter scanner independente. Atualização: validar assinatura antes de substituir, manter versão anterior. Não há benchmark novo ou aprovação física.

## Critério de liberação
P0/P1 aplicáveis aprovados com evidência, sem prometer proteção residente ou certificação. Próxima versão funcional só após alterações e testes; este commit documental não incrementa versão do binário. Não alterar histórico nem executar build pesada nesta rodada documental.
