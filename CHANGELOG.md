# Changelog

As mudanças notáveis deste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/).

## [Unreleased]

Adaptação deste fork ao DANFSe v2.1 (NT 008 v1.03.01, de 15/12/2026) e ao leiaute 1.02 da NFS-e.

### Adicionado

- Bloco "Simples Nacional", regime de IBS/CBS do optante e código da atividade do Simples.
- Leitura dos campos do leiaute 1.02 que mudaram de lugar ou de nome (finalidade, destinatário, CST, cClassTrib e ajustes da base). Notas no leiaute 1.01 continuam aceitas.
- Alíquota no Simples Nacional na linha dos tributos aproximados.
- Cidade e código postal de tomador, destinatário e intermediário no exterior.

### Alterado

- Posições, títulos e rótulos conforme a tabela 2.4.5 da NT.
- O valor líquido da NFS-e + IBS/CBS repete o valor líquido quando a DPS não traz o grupo IBSCBS.
- O município some do cabeçalho quando o item do código nacional é 99.

### Corrigido

- Situação e ambiente gerador seguem as descrições do leiaute. Antes, o código 102 (decisão judicial) saía como "Substituída" e o ambiente gerador 2 (Sistema Nacional) saía como "Homologação".
- Regime de apuração 3 do Simples Nacional não tinha descrição.

