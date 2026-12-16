# Relatório de validação runtime — Fase 4

**Gerado:** 2026-12-08
**Alvo:** `C:\repo\ControleFacil\backend-go`
**Escopo:** despesas, reformas e vendas, incluindo a rota Go de compatibilidade
para criação de reformas.

## Resumo

| Etapa | Status | Exit code | Resultado |
|---|---:|---:|---|
| Inicialização Go/NestJS | PASS | N/A | APIs prontas; `GET /partners` sem credenciais retornou o `401` esperado. |
| Testes direcionados + integração PostgreSQL | PASS | 0 | 23 testes passaram; 0 falhas; 0 ignorados; 3 pacotes Go. |
| `go vet ./...` | PASS | 0 | Sem problemas reportados. |
| `go build ./...` | PASS | 0 | Build concluído. |
| Testes direcionados NestJS | PASS | 0 | 4 suítes, 11 testes passaram. |
| `npm run build` NestJS | PASS | 0 | Build concluído. |
| Comparação HTTP NestJS ↔ Go | PASS | 0 | Despesas, reformas, alias de reforma e vendas comparados em runtime. |
| E2E no navegador | Não executado | N/A | Validação restrita ao backend; frontend e navegação não foram modificados. |

**Resultado geral:** PASS para a validação de backend da Fase 4. A aprovação
da fase e a autorização para iniciar a Fase 5 ainda dependem do usuário.

## Ambiente e isolamento

- Os testes Go foram executados em container Linux `golang:1.24`, pois a
  execução de binários temporários no Windows permanece bloqueada pela política
  de Controle de Aplicativo.
- PostgreSQL 16 foi iniciado como container descartável com armazenamento
  `tmpfs`, sem volume persistente. O runner iniciou as migrações em banco vazio;
  os containers foram removidos ao final.
- `GO_TEST_DATABASE_URL` existiu somente no ambiente local do container de
  testes. URL e credenciais sintéticas não são exibidas nem gravadas aqui.
- Para a comparação HTTP, NestJS e Go receberam explicitamente a configuração
  de processo apontando para a mesma base descartável e segredo JWT sintético.
  Nenhum arquivo `.env` foi lido ou exposto.
- Nenhum banco PRD/HML ou PostgreSQL persistente foi acessado.

## Comandos e resultados

Executados no container Go Linux conectado ao PostgreSQL descartável:

```text
go test -json ./internal/handler ./internal/repository ./migrations -count=1
Exit code: 0 — 23 testes passaram, 0 falharam, 0 ignorados; 3 pacotes.

go vet ./...
Exit code: 0

go build ./...
Exit code: 0
```

O teste de integração aplicou as migrações em banco vazio e executou novamente
o runner no banco já migrado. Cobriu persistência e relações das despesas,
reformas e vendas; defaults; validação de tipos de parceiros; upsert de venda;
transição de imóvel; histórico/eventos; e `ON DELETE SET NULL`.

No NestJS:

```text
npm test -- --runTestsByPath \
  src/acquisitions/acquisitions.service.spec.ts \
  src/acquisitions/dto/acquisition.dto.spec.ts \
  src/partners/partners.service.spec.ts \
  src/operations/operations.service.spec.ts
Exit code: 0 — 4 suítes, 11 testes passaram.

npm run build
Exit code: 0
```

A comparação HTTP foi executada por um harness PowerShell temporário; ele não
foi mantido no repositório. O harness iniciou o PostgreSQL, aplicou migrações
com `go run ./cmd/migrate`, iniciou `go run ./cmd/api` e `node dist/main.js`
com configurações de teste, depois fez as requisições autenticadas. Exit code
final: `0`.

## Comparação HTTP NestJS ↔ Go

O mesmo JWT emitido pelo login NestJS foi aceito pelas duas APIs. Os caminhos
protegidos sem token responderam `401`.

| Caso comparado | Resultado |
|---|---|
| `POST /expenses` | Resposta compatível; status inicial `PENDENTE`, campos Decimal/data e fallback do nome da empreiteira compatíveis. |
| `GET /expenses?propertyId=...` | Filtro e persistência compatíveis; a lista inclui a projeção do imóvel. |
| `PATCH /expenses/:id/status` e `DELETE /expenses/:id` | Atualização de status e remoção retornaram os formatos/status esperados. |
| Parceiro inválido para despesa | Ambas responderam `400`. |
| `POST /renovations` | Resposta compatível em valores Decimal, datas, status padrão e fallback do fornecedor. |
| `POST /operations/renovations` no Go | Retornou o mesmo status e formato de resposta que `POST /renovations`; teste unitário também confirma a mesma store, request e autenticação. |
| `GET /renovations?propertyId=...` | Filtro e persistência compatíveis. |
| Parceiro inválido para reforma | Ambas responderam `400`. |
| `POST /sales` | Upsert por imóvel, comprador, Decimal/data e demais campos comparados. |
| Parceiro inválido para venda | Ambas responderam `400`. |
| Leitura do imóvel após venda | As duas APIs retornaram status `VENDIDO`. |

### Diferença de caminho documentada

`frontend/src/PropertyOperationTab.tsx` envia criação de reforma para
`POST /operations/renovations`. O NestJS atual usa `@Controller()` sem prefixo
global e expõe `POST /renovations`; portanto, sua rota não inclui
`/operations`. Por autorização explícita do usuário, o Go expõe ambas as
rotas POST, protegidas por autenticação e ligadas ao mesmo handler e
repositório. A compatibilidade não alterou NestJS nem frontend.

## Issues, limites e pendências

- Uma primeira tentativa do harness HTTP parou antes de iniciar os serviços
  porque o assembly `System.Net.Http` não estava carregado no PowerShell.
  O assembly foi carregado explicitamente e a execução seguinte passou; não
  houve falha da aplicação nem alteração do banco.
- Não foram implementados nem alterados cálculos financeiros nesta fase. A
  regra atual de custos realizados/pendentes será tratada na Fase 5, sem
  alteração sem comparação e decisão do usuário.
- A comparação ao vivo não cobre navegador/UI, HML/PRD ou módulos de fases
  futuras.
- Nenhum NestJS, frontend, Docker Compose, ambiente compartilhado ou
  roteamento de produção foi alterado.
- Fases 5–11 continuam pendentes; não foram iniciadas.

```yaml
environment:
  docker: AVAILABLE — PostgreSQL 16 descartável com tmpfs
  node: AVAILABLE — testes/build NestJS e API local
  playwright: NOT_RUN — fluxo validado por HTTP; frontend inalterado
  infra-tier: PRIMARY(Docker-based) — PostgreSQL real descartável
  browser-tier: NOT_RUN — sem alteração de UI
startup: PASS — readiness HTTP confirmada nas duas APIs
integration: PASS — exit_code: 0; passed: 23, failed: 0, skipped: 0; handler, repository, migrations + PostgreSQL
e2e: PARTIAL — exit_code: 0; comparação autenticada por HTTP cobriu despesas, reformas, alias e venda; navegador/UI não cobertos
overall: PASS — validação backend da Fase 4 concluída; aprovação da fase depende do usuário
```
