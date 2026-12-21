# ZEUVORYX — plano comercial e gates de entrega

21/12/2026 | Autoria: Leonardo A Botelho | Issue #10

Estado: requisitos autorizados; implementação e compilação não comprovadas. Candidato proposto: 3.0.24 LAB comercial, sujeito à conferência da versão vigente antes de alterar manifestos. Não é release.

## Escopo
Preservar Olympus, Zeus, main, histórico, quarentena reversível, scanner próprio, relatórios, métricas reais, atualização validada de assinaturas e integração consultiva Defender. ClamAV opcional com cobertura parcial explícita quando indisponível. Retirar sala antiga da edição comercial e suas chamadas de inicialização; preparar módulo independente opcional, desativado por padrão, catálogo de jogos autorizados, processo separado sob demanda, sem privilégios elevados, sem bloquear scanner. Não alterar registro, Defender, SmartScreen ou políticas Windows para jogos. Controle parental e IA experimental fora da edição comercial até validação. Não anunciar proteção residente, antiransomware ou certificação sem evidência.

## Requisitos legais e distribuição
Revisar licenças SPDX e inventário SBOM de dependências, motores, bases e arte; cumprir avisos, atribuições, disponibilização de código quando exigida e condições de redistribuição (inclusive ClamAV GPL e componentes MIT conforme versões efetivas). Não presumir licença de marcas, ROMs, personagens ou imagens; catálogo somente com autorização documentada, links permitidos e termos por jogo. Preservar autoria sem reivindicar direitos de terceiros. Revisar LGPD (Lei 13.709/2018): minimização, finalidade, base legal, retenção, segurança, direitos do titular, transparência, relatórios locais e compartilhamento voluntário; não coletar telemetria sem fundamento e informação adequada. CDC (Lei 8.078/1990) e Decreto 7.962/2013: oferta verdadeira, identificação do fornecedor, preço e condições claras, suporte, arrependimento quando aplicável, política de reembolso e garantias legais; termos não afastam direitos obrigatórios. Preparar EULA, política de privacidade e avisos de terceiros antes de venda; revisão jurídica necessária. Não declarar conformidade ou certificação sem auditoria. Assinatura Authenticode e atualização assinada com verificação de integridade antes de produção.

## Compilação e regressão
Conferir HEAD e versão real; inventariar fontes e scripts geradores, implementar alterações na branch comercial, atualizar manifestos, changelog e memorando sem apagar registros. Executar testes Go/JS e pipeline Windows x64 existente após verificar configuração; validar instalador, reinstalação, desinstalação, instância única, preservação de dados, hashes SHA-256 e vínculo commit/artefato. Testar varredura rápida/completa/personalizada, cancelamento, cobertura parcial, relatórios, quarentena, EICAR seguro, Defender ativo, ClamAV opcional, idiomas e CPU/RAM em 2/4/8/16 GiB. Testar módulo jogos ausente/desativado, abertura/fechamento e falha isolada quando implementado; medir repouso. Registrar aprovados, falhos e não executados com evidências. Não promover main nem publicar release comercial sem autorização e validação física. Não inventar resultados.

## Pendências
Este commit é documental. Alterações funcionais, versão efetiva, CI, artefatos e homologação permanecem pendentes. Sala nova terá ambiente claro, evolução de TVs/consoles e robô anfitrião; conteúdo visual posterior.
