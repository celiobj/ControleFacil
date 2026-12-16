# Preparação reversível em teste — Fase 10

## Escopo e salvaguardas

A validação preparou o frontend existente para apontar, somente em um modo Vite
explícito, para NestJS ou Go em ambiente local. O NestJS continua sendo a API
padrão; não houve ativação, publicação, direcionamento do frontend normal ao
Go ou início da Fase 11.

O launcher cria o PostgreSQL `postgres:16` com `tmpfs`, em
`127.0.0.1:15440`, com bancos independentes `controlefacil_nest_test` e
`controlefacil_go_test`. As 23 migrações Prisma foram aplicadas somente nesses
bancos descartáveis. Os serviços usam `APP_ENV=local`, segredo JWT aleatório,
pastas de upload distintas e portas `3330` (NestJS), `3332` (Go) e `5174`
(frontend de teste). O modo Vite não carrega arquivos `.env`; a URL de cada API
é fixada para loopback. Nenhum banco PRD/HML foi acessado.
Embora a CLI Prisma tenha informado carregar `.env`, cada saída de migração
identificou explicitamente `127.0.0.1:15440` e um banco `_test`; a variável
`DATABASE_URL` foi sobrescrita no processo antes de cada execução.

## Alterações

- `frontend/src/api-base-url.js` resolve destinos especiais apenas quando
  `import.meta.env.MODE === "phase10"`; nos outros modos, preserva a escolha
  atual entre portas `3000` e `3001`.
- `frontend/src/api.ts`, `frontend/src/App.tsx`,
  `frontend/src/vite-env.d.ts`, `frontend/src/styles.css` e
  `frontend/vite.config.ts` adicionam o alvo de teste explícito, rótulo visível,
  isolamento de token por backend, remoção do seletor PRD/HML no modo de teste
  e desativação do carregamento de `.env` somente nesse modo.
- `scripts/start-phase10-test.ps1` prepara o banco descartável, aplica
  migrações somente nele e inicia os serviços locais.
- `scripts/start-phase10-test-frontend.ps1`,
  `scripts/stop-phase10-test-frontend.ps1` e
  `scripts/stop-phase10-test.ps1` fornecem alternância e rollback restritos
  aos processos/container registrados.
- `scripts/phase10-integration.mjs` verifica a configuração do frontend e
  compara um fluxo autenticado entre os dois backends.
- O script `test` da raiz executa testes do resolvedor de API e a suíte Jest
  NestJS existente.

## Verificações e resultados

| Verificação | Resultado |
|---|---|
| Testes do alvo de API (normal, NestJS, Go e destino inválido) | 3 passaram |
| Jest NestJS | 11 suítes, 30 testes passaram |
| Build/type-check do frontend | Passou |
| Inicialização dos serviços e prontidão | NestJS e Go responderam `401` sem token; frontend serviu em `5174` |
| PostgreSQL e migrações | 23 migrações aplicadas separadamente em cada banco descartável |
| Integração com frontend configurado para NestJS | Passou |
| Integração com frontend configurado para Go | Passou |
| Fluxo autenticado comparado em ambos | Registro/login, criação/listagem/detalhe de imóvel, checklist (56 itens), evento com usuário, upload/listagem/download/remoção de documento, dashboard e preflight CORS passaram |
| Navegador integrado | Login carregado e rótulo correto observado para NestJS e Go; o seletor PRD/HML não aparece no modo de teste |

O frontend de teste foi iniciado para cada alvo, validando a troca entre
NestJS e Go sem compartilhar tokens. A tentativa inicial de inicialização
encontrou uma opção de CLI Vite inexistente; ela foi removida e o isolamento
foi movido para `vite.config.ts`. A execução posterior passou. O helper de
gravação de fluxo Playwright e o validador de plano TypeScript não estavam
disponíveis nesta sessão; por isso, não foi gravado um clique-a-clique. Foi
usado o fallback HTTP prescrito, mais a inspeção do login no navegador.

O build do frontend mantém o aviso já existente de bundle acima de 500 kB
(aprox. 920 kB minificado). A CLI Prisma também emitiu o aviso de depreciação
de `package.json#prisma`; nenhuma atualização de dependência foi feita.

## Alternância e rollback

O padrão de desenvolvimento continua NestJS:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\start-phase10-test.ps1 -ApiTarget nestjs
```

Para trocar para Go, pare somente o frontend de teste e reinicie-o com o alvo:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\stop-phase10-test-frontend.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\start-phase10-test-frontend.ps1 -ApiTarget go
```

Para voltar ao NestJS, use o mesmo procedimento com `-ApiTarget nestjs`.
Rollback completo:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\stop-phase10-test.ps1
```

O rollback remove os registros de teste junto com os bancos `tmpfs` e apaga os
uploads/logs temporários. A API padrão não é alterada por qualquer uma dessas
operações.

## Pendências

- A interação completa de ponta a ponta no navegador deve ser repetida quando
  o recorder Playwright dedicado estiver disponível; nesta sessão o fluxo foi
  coberto por HTTP e a tela de login foi inspecionada sem interação.
- A Fase 11 e qualquer ativação do Go continuam aguardando revisão e
  autorização explícita.
