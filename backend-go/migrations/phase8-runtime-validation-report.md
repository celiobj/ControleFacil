# Validação runtime da Fase 8

## Escopo

Comparação das rotas autenticadas de eventos, checklist, regularização e posse
entre NestJS e Go:

- `GET /properties/:propertyId/events`
- `POST /properties/:propertyId/events`
- `GET /properties/:propertyId/checklist`
- `POST /properties/:propertyId/checklist/items`
- `PATCH /checklist/items/:itemId`
- `GET /properties/:propertyId/regularization`
- `POST /properties/:propertyId/regularization`
- `PATCH /regularization/:id`
- `GET /properties/:propertyId/regularization/tasks`
- `POST /properties/:propertyId/regularization/tasks`
- `PATCH /regularization/tasks/:id`
- `GET /properties/:propertyId/possession`
- `POST /properties/:propertyId/possession`
- `PATCH /possession/:id`

O contrato de referência continua em [API_CONTRACTS.md](../docs/API_CONTRACTS.md).
Nenhuma rota ou configuração do frontend foi alterada e nenhuma migração de
schema foi criada.

## Ambiente seguro

Os dois backends usaram um PostgreSQL 16 descartável com armazenamento `tmpfs`;
as suítes de integração receberam URLs apenas para bancos locais com nome de
teste. O `DATABASE_URL` de cada servidor apontou explicitamente para esse
container. A instância NestJS foi iniciada com diretório temporário isolado
para não carregar arquivos de ambiente PRD/HML. Os dados e servidores foram
descartados ao final.

Nenhum banco persistente, PRD ou HML foi acessado. Nenhuma alteração foi feita
no schema Prisma, frontend ou configuração de roteamento.

## Comportamentos comparados

- **Autenticação e permissões:** o mesmo JWT obtido pelo login NestJS foi
  aceito pelo Go. As 14 rotas da Fase 8 retornaram `401` sem bearer token.
  Ambas as APIs aplicam apenas autenticação JWT, sem autorização adicional por
  papel, como no NestJS atual.
- **Eventos e histórico:** listagem vazia, criação com data/tipo/título/
  descrição e projeção do autor `{id,name}` coincidiram. Uma transição de
  status do imóvel gravou o histórico e o evento `STATUS_CHANGE` nas duas APIs.
- **Checklist:** ambas retornaram os 56 itens padrão e o mesmo progresso;
  criação de item personalizado manteve `category = stage` e `title = task`.
  Atribuição a usuário ativo, estados `CONCLUIDO`, `EM_ANDAMENTO` e
  `NAO_APLICAVEL`, `completedAt` e progresso foram comparados. Um checklist de
  57 itens, com um item não aplicável e um concluído, retornou progresso de
  2%; `NAO_APLICAVEL` ficou fora do denominador. Repetir a reconciliação não
  duplicou itens.
- **Regularização:** GET inicial retornou `null` e a lista de tarefas `[]`.
  Criação/upsert gerou 14 tarefas padrão; a inclusão de tarefa personalizada
  preservou categoria, responsável, custo Decimal e vínculo de usuário. Foram
  comparadas transições de status, definição/limpeza de `completedAt`,
  atualização da regularização e nova reconciliação sem remover tarefa custom.
- **Posse:** GET inicial retornou `null`. As duas APIs produziram o mesmo
  registro e alerta para `OCCUPIED`; ao transicionar para `VACANT`, o alerta
  passou a `null`. O DTO não aceita `occupant`; a coluna existente continuou
  `null` nas respostas. Enum inválido foi rejeitado com `400`.
- **Validações de responsável:** checklist e tarefa de regularização
  atribuídos a usuário inexistente/inativo foram rejeitados com `404` nas duas
  APIs.
- **Relações:** a integração PostgreSQL confirmou a projeção de usuário em
  eventos, checklist e tarefas de regularização. Excluir o usuário de teste
  aplicou `ON DELETE SET NULL` nas três relações.

As comparações ignoraram somente UUIDs e timestamps gerados independentemente
pelas duas APIs; campos de contrato, datas fornecidas, estado, relações e
respostas foram comparados.

## Verificações

| Comando/verificação | Resultado |
|---|---|
| `go test ./... -count=1` | Passou em container Linux Go 1.24; integração executada em PostgreSQL 16 descartável e vazio. |
| `go vet ./...` | Passou em container Linux Go 1.24. |
| `go build ./...` | Passou em container Linux Go 1.24; a compilação Windows também passou. |
| Testes direcionados NestJS de checklist e regularização | 2 suítes, 2 testes passaram. |
| `npm run build` no NestJS | Passou. |
| Comparação HTTP NestJS ↔ Go | Passou nos fluxos e transições descritos acima. |
| Proteção das rotas | As 14 rotas retornaram `401` sem autenticação. |

## Pendências e limites

- Não há divergência conhecida na superfície implementada da Fase 8.
- A ausência de autorização baseada em papel é comportamento do NestJS atual e
  foi preservada; qualquer mudança nesse modelo exigiria decisão funcional
  separada.
- O Windows bloqueia a execução dos binários de teste pela política de Controle
  de Aplicativo; por isso, a suíte Go completa foi executada no container
  Linux.
- Na data desta validação, a Fase 9 ainda não havia sido iniciada. A interface
  React não fez parte desta validação.
