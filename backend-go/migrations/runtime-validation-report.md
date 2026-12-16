# Relatório de validação runtime — Fase 3

**Gerado:** 2026-12-08
**Alvo:** `C:\repo\ControleFacil\backend-go`
**Escopo:** autenticação já existente e endpoints de aquisições, parceiros e
leilões; comparação com os contratos e comportamento NestJS.

> Relatório histórico da validação da Fase 3, anterior à aprovação dessa fase
> e ao início da Fase 4. Os números e escopo abaixo pertencem somente àquela
> execução; o estado atual está em [README.md](README.md).

## Resumo

| Etapa | Status | Exit code | Resultado |
|---|---:|---:|---|
| Inicialização Go/NestJS | PASS | N/A | As duas APIs ficaram acessíveis na configuração local de teste. A requisição sem autenticação a `/partners` retornou o `401` esperado. |
| Testes direcionados + integração PostgreSQL | PASS | 0 | 20 testes passaram; 0 falhas; 0 ignorados; 3 pacotes. |
| `go vet ./...` | PASS | 0 | Sem problemas reportados. |
| `go build ./...` | PASS | 0 | Build concluído. |
| Jest NestJS direcionado | PASS | 0 | 4 suítes e 11 testes passaram. |
| `npm run build` NestJS | PASS | 0 | Build concluído. |
| Comparação HTTP NestJS ↔ Go | PASS | 0 | Fluxos autenticados da Fase 3 e comportamentos de erro comparados. |
| E2E no navegador | Não executado | N/A | Fora do escopo desta validação de backend; frontend e navegação não foram modificados. Não representa validação visual/browser. |

**Resultado geral naquela execução:** PASS para a validação de backend da
Fase 3, com os limites acima. A Fase 3 foi aprovada posteriormente e a Fase 4
foi autorizada.

## Ambiente e isolamento

- Windows bloqueou a execução direta de binários temporários de teste pela
  política de Controle de Aplicativo. Os testes Go foram executados em
  `golang:1.24` no Docker Desktop, sem contornar essa política.
- PostgreSQL 16 foi iniciado como container descartável, com `tmpfs` e sem
  volume persistente. O banco continha `test` no nome e foi removido após a
  validação.
- `GO_TEST_DATABASE_URL` foi definido somente no ambiente do container local
  de teste. A URL e as credenciais sintéticas não são exibidas nem gravadas
  neste relatório.
- Para a comparação HTTP, NestJS e Go receberam configuração de processo
  apontando explicitamente para o mesmo banco descartável e segredo JWT
  sintético. Não foram lidos nem impressos valores de arquivos `.env`.
- Não houve conexão ou execução de migrações em PRD/HML ou em PostgreSQL
  persistente.

## Comandos e resultados

Executados no container Go Linux, conectado ao PostgreSQL descartável:

```text
go test -json ./internal/handler ./internal/repository ./migrations -count=1
Exit code: 0 — 20 passed, 0 failed, 0 skipped; 3 pacotes passaram.

go vet ./...
Exit code: 0

go build ./...
Exit code: 0
```

O teste PostgreSQL executou o runner em banco vazio, conferiu o histórico e
executou o runner novamente no banco já migrado. A integração percorreu os
módulos de usuários, imóveis, aquisições, parceiros e leilões, incluindo
relacionamentos, histórico e efeitos de status.

No backend NestJS:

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

## Comparação HTTP NestJS ↔ Go

As duas APIs foram iniciadas contra o banco PostgreSQL descartável migrado.
O fluxo registrou e autenticou um usuário no NestJS e reutilizou o JWT nas
requisições autenticadas ao NestJS e ao Go, verificando a interoperabilidade
do token no segredo de teste. O harness PowerShell temporário foi removido ao
fim da execução.

| Caso comparado | Resultado |
|---|---|
| Rotas protegidas `/partners` sem credenciais | Ambas retornaram `401`. |
| Criação de parceiro com campos opcionais vazios | Ambas normalizaram os campos para `null`. |
| Criação de aquisição | Valores Decimal e datas na resposta foram compatíveis. |
| Aquisição duplicada para o mesmo imóvel | Ambas retornaram conflito `409`. |
| Criação de leilão com IDs de leiloeiro/corretor | Nomes de parceiros e campos comparados foram compatíveis. |
| Parceiro de tipo inválido para leilão | Ambas retornaram `400`. |
| Leilão e efeito no imóvel | Leitura posterior retornou status `ARREMATADO` nas duas APIs. |

## Limitações e pendências

- Os testes Jest do NestJS usam mocks; a comparação HTTP confirmou persistência
  na base descartável por meio das APIs Go, mas não executou um conjunto
  equivalente de testes NestJS com banco real.
- A comparação ao vivo foi limitada aos fluxos da Fase 3; não valida módulos
  ainda não migrados, interface React, navegador ou operação em HML/PRD.
- A execução de binários de teste no Windows permanece bloqueada. Para esta
  validação, os comandos foram executados no container Linux autorizado.
- Não foram alterados NestJS, frontend, Docker Compose, configurações de
  ambientes compartilhados ou roteamento de produção.
- Na data deste relatório, as Fases 4–11 ainda não haviam sido iniciadas. A
  Fase 4 foi implementada e validada posteriormente; consulte
  [phase4-runtime-validation-report.md](phase4-runtime-validation-report.md)
  para os resultados atuais dessa fase.

```yaml
environment:
  docker: AVAILABLE — PostgreSQL 16 descartável em container Linux com tmpfs
  node: AVAILABLE — usado para build/testes direcionados e inicialização NestJS
  playwright: NOT_RUN — teste de navegador fora do escopo desta fase backend
  infra-tier: PRIMARY(Docker-based) — PostgreSQL descartável real
  browser-tier: NOT_RUN — frontend não alterado; comportamento visual não validado
startup: PASS — Go e NestJS iniciados; readiness confirmada por resposta HTTP esperada
integration: PASS — exit_code: 0; passed: 20, failed: 0, skipped: 0; handler, repository, migrations + PostgreSQL
e2e: NOT_RUN — exit_code: n/a; fluxos exercitados por HTTP entre APIs; navegador não coberto
overall: PASS — validação backend da Fase 3; aprovação posterior registrada no README atual
```
