# AI Usage Tracker

## Fluxo de trabalho

- Consulte o enunciado local em `docs/case.html` e a fase em andamento no `TODO.md`. Mantenha o enunciado original, a cópia e o checklist fora do Git.
- Faça commits pequenos, com um objetivo por commit. Ao terminar cada fase, atualize o `TODO.md` local com o que foi verificado e o que continua pendente.
- Registre cada uso de IA em `AI-LOG.md`, incluindo o pedido, a contribuição e a revisão realizada.
- O agente não tem acesso ao Docker. Nunca execute comandos Docker, inclusive por meio de scripts, testes ou Makefile.
- Quando uma etapa exigir Docker, pare e escreva **PAUSA MANUAL**. Entregue os comandos prontos para Git Bash, indique a pasta de execução e o resultado esperado. Aguarde o OK do usuário ou o erro colado antes de continuar.

## Stack e requisitos

- Use Go 1.22+ na API, Angular 17+ no frontend e DynamoDB no LocalStack. O Docker Compose deve subir os três serviços com `docker compose up` e criar a tabela automaticamente. Use as portas 8080 para a API, 4200 para o frontend e 4566 para o LocalStack.
- Configure endpoint, tabela e porta por variáveis de ambiente. Registre requisições e erros da API. Documente no README como as chaves do DynamoDB atendem à gravação, à listagem recente e à consulta mensal por pessoa.
- `POST /events` exige `event_id` UUID, `developer_id` não vazio, `tool` entre devin, copilot e bedrock, `quantity > 0`, `cost_usd >= 0` e timestamp ISO-8601 até o instante atual. As unidades são ACUs, requisições e tokens, respectivamente. Grave eventos válidos e devolva 201. Para inválidos, devolva 400 com todos os erros em `errors`, cada um com `field` e `message`.
- `GET /developers/{developer_id}/events` devolve `items` em ordem do mais recente para o mais antigo. O parâmetro `limit` tem padrão 20 e máximo 100.
- `GET /developers/{developer_id}/summary` aceita `month=AAAA-MM` e assume o mês atual em UTC quando omitido. Inclua pessoa, mês, custo total, total de eventos, última atividade e, por ferramenta, quantidade, custo e contagem. Retorne 400 para parâmetros inválidos e 404 para pessoa sem dados.
- `GET /health` verifica o acesso ao DynamoDB. Responda 200 quando saudável e 503 em caso de indisponibilidade.
- A tela Angular consulta por pessoa e mês, mostra os totais e a última atividade em cards, detalha o consumo por ferramenta e lista eventos recentes. Trate carregamento, erro e resultado vazio. Documente a ligação entre frontend e API.
- Teste a validação e o cálculo do resumo em Go e pelo menos um service ou componente Angular. O seed em `scripts/seed.sh` deve enviar pela API ao menos 15 eventos válidos, cobrindo três ou mais pessoas, as três ferramentas e mais de um mês, além de dois ou três eventos inválidos.

## Avaliação e entrega

- Os essenciais são a inicialização completa pelo Compose, os quatro endpoints funcionais, a validação com todos os erros, a persistência no DynamoDB, a ordenação e os totais corretos, a tela consumindo a API, o build e os testes passando e o README com instruções e declaração de uso de IA.
- Têm peso alto a separação de responsabilidades em Go, nomes claros, tratamento de erros, semântica HTTP, justificativa das chaves, componentes e services tipados, estados da tela e testes de comportamento.
- O README deve explicar como rodar e testar, trazer exemplos da API e registrar modelagem, decisões, limitações, como resolver pendências e como a IA foi usada.
- Priorize os essenciais antes dos diferenciais opcionais de deduplicação com 409, paginação, logs JSON, encerramento gracioso, build multi-stage, CI, OpenAPI, Makefile e testes de integração com LocalStack.
- Entregue um repositório acessível à avaliação. Na apresentação de 15 minutos, explique as decisões, demonstre um evento válido percorrendo a API até a tela e um inválido recebendo 400, e discuta aprendizados e melhorias.
