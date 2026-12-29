# Registro de uso de IA

Acrescente uma entrada para cada uso de IA, com data, ferramenta, pedido, contribuição e conferência realizada.

## 2026-12-29 — Codex — Preparação do repositório

- **Pedido** — Ler o case e o checklist, verificar o ambiente e preparar a estrutura inicial e as regras de trabalho.
- **Contribuição** — Cópia local do case, criação das pastas, configuração do Git e resumo dos requisitos e critérios em `AGENTS.md`.
- **Conferência** — O agente consultou as versões das ferramentas e verificou a cópia e as exclusões do Git. A revisão do contrato pelo candidato está pendente.

## 2026-12-29 — Codex — Pré-requisitos por fase

O usuário confirmou que tem o Docker Desktop e perguntou quando precisará do Go. O agente consultou o checklist e registrou que a primeira etapa com comandos Go é a fase 2, de implementação e testes da API.

## 2026-12-29 — Codex — Modelagem e infraestrutura

O usuário autorizou seguir o checklist por fases. O agente documentou as três operações no DynamoDB, os limites da chave composta para deduplicação e a opção transacional. Preparou o serviço LocalStack, o script de criação da tabela e a verificação de saúde. A execução no Docker depende da confirmação do usuário.

O usuário executou a verificação no Docker Desktop e confirmou a tabela ativa com as duas chaves esperadas. O agente registrou o resultado no checklist local e conferiu o ambiente Windows a pedido do usuário para disponibilizar o Go.

## 2026-12-29 — Codex — Histórico e fluxo de branches

O usuário revisou as regras de trabalho e pediu continuidade com commits sequenciais. O agente comparou o checklist ao histórico, preservou os commits de preparação e infraestrutura na develop e alinhou a main local à referência de entrega. Itens de leitura pessoal ficam abertos até a confirmação do usuário e permitem que o trabalho técnico avance.

## 2026-12-29 — Codex — API de gravação

Seguindo a fase 2, o agente implementou o registro de eventos, a validação por campo, a normalização para UTC, a gravação pelo AWS SDK v2 e a consulta de saúde da tabela. Executou `go vet ./...` e `go test ./...` na pasta da API. Os testes verificaram a lista de campos inválidos, custo zero, data futura e conversão de fuso. A demonstração ponta a ponta com os serviços juntos pertence à fase de integração.
