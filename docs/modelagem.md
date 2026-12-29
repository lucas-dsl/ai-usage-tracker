# Eventos de consumo no DynamoDB

Cada item de `usage_events` representa um uso de ferramenta. A chave de partição é `developer_id` (String). A chave de ordenação é `timestamp_event_id` (String), por exemplo `2026-12-15T10:30:00.000Z#8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c`. O restante do evento fica no mesmo item.

| Operação | Acesso à tabela |
|---|---|
| Registrar consumo | Normalize o instante para UTC com três casas de milissegundos e sufixo Z. Concatene o UUID após o separador e grave o item com `PutItem`. |
| Listar eventos recentes | Use `Query` com igualdade em `developer_id`, `ScanIndexForward=false` e o limite solicitado. Se uma página terminar antes do limite, continue pela `LastEvaluatedKey` até completar a lista ou esgotar os itens. |
| Resumir um mês | Use `Query` na mesma partição com `begins_with(timestamp_event_id, "2026-12-")` para dezembro de 2026. Percorra todas as páginas para somar custo, contar eventos e acumular quantidade por ferramenta. O maior timestamp é a última atividade do mês. |

O formato fixo faz a ordenação textual acompanhar a cronologia em UTC. Eventos distintos no mesmo milissegundo coexistem, com o UUID como desempate. As três operações usam a tabela principal e dispensam índices adicionais. O custo do resumo cresce com os eventos da pessoa naquele mês, e uma pessoa com volume excepcional pode concentrar carga em uma chave. Uma agregação mensal pré-calculada reduziria a leitura e exigiria manter os totais consistentes a cada escrita.

## Reenvio de eventos

Uma segunda gravação com a mesma chave composta substitui o item. Se o mesmo UUID chegar com outro instante ou pessoa, a chave muda e ambos podem entrar no resumo. Uma condição de ausência na gravação protege apenas a chave composta.

Para garantir unicidade global de `event_id`, uma opção é criar uma tabela de IDs recebidos com o UUID como chave. Uma transação grava o marcador com condição de ausência e o evento na tabela principal. Se o marcador já existir, a API responde 409. Isso acrescenta armazenamento e uma escrita transacional por evento.
