# Ativação PRD — Fase 11

## Resultado

A API Go foi ativada neste ambiente usando `APP_ENV=prd`, atendendo em
`0.0.0.0:3000`. O build normal do frontend está servido em `0.0.0.0:4173` e
usa o modo PRD normal, cujo destino de API é a porta `3000`.

Antes da ativação, as portas `3000` e `4173` estavam livres; portanto, não
havia processo NestJS PRD ativo para encerrar. O código NestJS foi preservado
para rollback. HML não foi acessado. Nenhuma migração ou fluxo de escrita com
dados de teste foi executado contra PRD/HML, e nenhum release externo foi
publicado.

O worker autorizado de cancelamento de negociações vencidas inicia com a API.
O log confirmou a inicialização do servidor e não registrou erro do worker;
nenhuma contagem de cancelamentos foi registrada durante a verificação.

## Alterações

- `scripts/start-go-prd.ps1` compila e inicia a API Go e o build normal do
  frontend, valida prontidão, e registra somente os processos iniciados e seus
  logs em `%TEMP%`.
- `scripts/stop-go-prd.ps1` valida identidade dos processos registrados,
  encerra somente esses processos e confirma que as portas foram liberadas.
- `scripts/start-prd.cmd` e `scripts/start-production.cmd` iniciam Go em PRD.
- `scripts/start-prd-nestjs.cmd` preserva o launcher de rollback do NestJS.
- `scripts/start-local-environments.cmd` compila NestJS antes de ativar Go em
  PRD e depois inicia NestJS em HML.

Não houve alteração de schema, configuração padrão do frontend para outros
ambientes ou código de negócio nesta fase.

## Verificações

| Verificação | Resultado |
|---|---|
| Parser PowerShell e `git diff --check` | Passaram |
| `go test ./... -count=1` | Passou em container Linux Go 1.24 com PostgreSQL 16 descartável em `tmpfs` e rede Docker interna; o pacote de documentos também validou a criação de symlink nesse ambiente |
| `go vet ./...` e `go build ./...` | Passaram no container Linux |
| Testes Go no Windows | `go test ./...` foi bloqueado apenas pelo privilégio de symlink do Windows em `TestStorageRejectsTraversalAndSymlinkEscape`; a suíte completa passou no container Linux |
| Build/type-check do frontend | Passou; Vite reportou chunk JavaScript acima de 500 kB (aprox. 920 kB minificado) |
| API em PRD | `GET /users` sem token retornou `401` |
| Frontend PRD | `GET /` e o bundle JavaScript retornaram `200` |
| Processos e portas | PIDs corresponderam aos executáveis registrados; portas `3000` e `4173` em escuta |
| Teste PostgreSQL | Container descartável removido e porta temporária fechada |
| Migrações e dados de teste em PRD/HML | Nenhuma migração executada; nenhum dado de teste criado; HML não acessado |

O build do frontend manteve um aviso não bloqueante de tamanho do bundle. A
ativação não incluiu interações autenticadas ou operações de escrita contra
PRD.

## Rollback

Para encerrar Go PRD e o frontend, depois retornar ao NestJS:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\stop-go-prd.ps1
scripts\start-prd-nestjs.cmd
```

O rollback foi preparado e revisado, mas não executado para manter a ativação
autorizada. Os logs e o manifesto de processos do Go permanecem em
`%TEMP%\controlefacil-phase11-prd`.

## Pendências

- Revisão do usuário após a ativação.
- A execução do rollback continua pendente; nenhum ambiente adicional será
  alterado antes da revisão.
