# Segurança de acesso e autorização

Revisão do estado local da branch `secondVersionGO`, em 2026-12-15. Esta matriz descreve as rotas encontradas no código e não comprova qual versão está efetivamente executando em qualquer servidor. Não houve acesso à VPS nem a bancos de produção.

## Escopo e runtimes

O runtime Go é a API selecionada pela composição de VPS versionada em [`deployment/vps/compose.yaml`](../deployment/vps/compose.yaml), que constrói `backend-go`. Os próprios documentos de deployment qualificam essa configuração como proposta; portanto, o estado real de produção não foi confirmado.

O repositório também contém um runtime NestJS. Os scripts locais o identificam como HML e o Go como PRD, mas isso não substitui a confirmação da infraestrutura. A tabela NestJS ao final é mantida separada para que sua exposição não seja confundida com a matriz Go.

No Go, as rotas de domínio são registradas quando o store correspondente é fornecido. O `main` fornece todos os stores. A fonte da matriz Go é [`backend-go/internal/handler/router.go`](../backend-go/internal/handler/router.go).

## Legenda

- **Público:** não exige JWT.
- **JWT — qualquer papel:** exige JWT válido, conta ativa e `session_version` correspondente à versão atual no banco.
- **JWT — ADMIN ou INVESTIDOR:** rota de escrita bloqueada para `CONSULTA`, conforme o papel atual consultado no banco.
- **ADMIN:** exige JWT e papel `ADMIN` consultado no banco no momento da requisição.
- **CONSULTA:** somente leitura em rotas autenticadas de domínio; não acessa administração de usuários.

## Matriz — API Go

| Método | Endpoint | Permissão |
|---|---|---|
| POST | `/auth/login` | Público |
| POST | `/auth/register` | Público somente quando `AUTH_REGISTRATION_ENABLED=true`; caso contrário, responde 403. Quando habilitado, cria `INVESTIDOR`. |
| GET | `/users/assignees` | JWT — qualquer papel |
| GET | `/users` | ADMIN |
| POST | `/users` | ADMIN |
| PATCH | `/users/:id` | ADMIN |
| PATCH | `/users/:id/password` | ADMIN |
| DELETE | `/users/:id` | ADMIN |
| GET | `/properties` | JWT — qualquer papel |
| POST | `/properties` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id` | JWT — qualquer papel |
| PATCH | `/properties/:id` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/properties/:id` | JWT — ADMIN ou INVESTIDOR |
| POST | `/properties/import/caixa/text` | JWT — ADMIN ou INVESTIDOR |
| GET | `/acquisitions` | JWT — qualquer papel |
| POST | `/acquisitions` | JWT — ADMIN ou INVESTIDOR |
| GET | `/acquisitions/:id` | JWT — qualquer papel |
| PATCH | `/acquisitions/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/partners` | JWT — qualquer papel |
| POST | `/partners` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/partners/:id` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/partners/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/auctions` | JWT — qualquer papel |
| POST | `/auctions` | JWT — ADMIN ou INVESTIDOR |
| GET | `/expenses` | JWT — qualquer papel |
| POST | `/expenses` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/expenses/:id/status` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/expenses/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/renovations` | JWT — qualquer papel |
| POST | `/renovations` | JWT — ADMIN ou INVESTIDOR |
| POST | `/operations/renovations` | JWT — ADMIN ou INVESTIDOR (rota de compatibilidade) |
| GET | `/sales` | JWT — qualquer papel |
| POST | `/sales` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id/financial` | JWT — qualquer papel |
| GET | `/properties/:id/scenarios` | JWT — qualquer papel |
| POST | `/properties/:id/scenarios` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/scenarios/:id` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/scenarios/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/dashboard` | JWT — qualquer papel |
| GET | `/reports/profit` | JWT — qualquer papel |
| GET | `/reports/expenses` | JWT — qualquer papel |
| GET | `/reports/profit.csv` | JWT — qualquer papel |
| GET | `/properties/:id/documents` | JWT — qualquer papel |
| POST | `/properties/:id/documents` | JWT — ADMIN ou INVESTIDOR |
| GET | `/documents/:id/download` | JWT — qualquer papel |
| PATCH | `/documents/:id` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/documents/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id/events` | JWT — qualquer papel |
| POST | `/properties/:id/events` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id/checklist` | JWT — qualquer papel |
| POST | `/properties/:id/checklist/items` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/checklist/items/:itemId` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id/regularization` | JWT — qualquer papel |
| POST | `/properties/:id/regularization` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id/regularization/tasks` | JWT — qualquer papel |
| POST | `/properties/:id/regularization/tasks` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/regularization/:regularizationId` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/regularization/tasks/:taskId` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id/possession` | JWT — qualquer papel |
| POST | `/properties/:id/possession` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/possession/:possessionId` | JWT — ADMIN ou INVESTIDOR |

O middleware global também responde `OPTIONS` com 204 sem executar handlers de dados. Não há outras rotas públicas de dados no router Go; caminhos não registrados recebem 404.

### Regras de autorização e isolamento — Go

- As rotas `/users` (exceto `/users/assignees`) consultam a conta atual e exigem `ADMIN`; o papel do token, isoladamente, não autoriza operações administrativas. Isso impede que `INVESTIDOR` crie usuários, altere papéis, promova a própria conta ou outra, desative usuários ou redefina senhas.
- `/users/assignees` retorna somente os campos necessários ao fluxo de atribuição.
- As rotas de imóveis e operações permitem leitura a contas autenticadas e ativas; `CONSULTA` não pode usar métodos de escrita. ADMIN e INVESTIDOR mantêm o acesso anterior.
- O GET de checklist normalmente inicializa dados ausentes. Para `CONSULTA` ele apenas lê o checklist existente; retorna `null` se ainda não houver checklist, sem criar itens ou registro.
- O modelo Prisma relaciona imóveis a aquisições, despesas, documentos, checklists, regularizações, posse, eventos e operações, mas não define proprietário ou tenant para imóveis. `PropertyEvent.userId` identifica o autor do evento; campos de usuário responsável representam atribuição, não propriedade. Portanto, não há base no modelo para filtrar indiscriminadamente por `user_id`.
- Os identificadores enviados pela API selecionam registros, mas não representam uma fronteira entre investidores no modelo atual. A autorização observada é de acesso à carteira compartilhada, não de propriedade individual. Não foi implementado isolamento por usuário nem alteração de dados para impor uma regra de negócio não definida.
- Por consequência, no Go, qualquer conta autenticada pode acessar os registros da carteira compartilhada, inclusive documentos por imóvel ou ID. No NestJS, as rotas de documentos estão temporariamente bloqueadas conforme descrito no Bloco 2. Se cada investidor deveria ver somente parte da carteira, falta definir a relação de compartilhamento/propriedade antes de implementar a restrição.

## Revisão JWT — Go

A emissão usa HS256, `sub`, `iat`, `exp` (8 horas) e `session_version`. A verificação restringe explicitamente o algoritmo a HS256, valida a assinatura, expiração e `iat`, e rejeita tokens sem `sub`, `iat`, `exp` ou versão da sessão. O segredo vem de `JWT_SECRET`; o processo falha se estiver vazio. Nenhum segredo ou token é incluído neste documento.

Em cada rota protegida, o backend consulta a conta atual, rejeita conta inexistente ou inativa e exige igualdade entre `session_version` e a versão assinada. O papel também é consultado no banco; mudanças de papel não dependem de claims antigas.

### Migration e impacto de sessões

A migration `20261215140000_add_user_session_version` adiciona `session_version INTEGER NOT NULL DEFAULT 1` aos usuários existentes e novos. Um gatilho no PostgreSQL incrementa a versão atomicamente quando `password_hash`, `role` ou `active` mudam, inclusive na reativação. Alterações apenas de nome não a incrementam. Os dois runtimes usam a mesma coluna e claim JWT `session_version`, quando apontados ao mesmo banco e segredo compatível.

**Impacto:** após implantar os novos runtimes, todos os tokens antigos, inclusive os com `account_updated_at_unix_nano` e os do NestJS sem versão, serão recusados; todos precisarão entrar novamente. A migration deve ser aplicada antes do novo código. Durante uma implantação mista, instâncias antigas ainda não verificam a nova versão: coordene a substituição dos dois runtimes e evite deixá-los expostos em paralelo.

Reversão técnica, a ser planejada e validada fora de produção: parar os novos runtimes, executar `DROP TRIGGER users_session_version_before_update ON users`, `DROP FUNCTION bump_user_session_version()` e `ALTER TABLE users DROP COLUMN session_version`, restaurar código compatível com o esquema anterior e reconciliar o histórico de migration com o procedimento apropriado. Reverter perde as versões atuais e não restaura sessões antigas automaticamente. Não executar estes comandos em produção sem um plano aprovado.

## Runtime NestJS — inventário paralelo (indicado como HML/local)

Esta tabela não substitui a matriz Go. `JwtGuard` valida HS256, expiração, sujeito e versão da sessão, consulta conta ativa e papel atual no banco e bloqueia escrita para `CONSULTA`; as rotas administrativas também exigem `AdminGuard`. O GET de checklist para `CONSULTA` é somente leitura e retorna `null` quando ausente.

| Método | Endpoint | Permissão atual |
|---|---|---|
| POST | `/auth/login` | Público |
| POST | `/auth/register` | Público somente quando `AUTH_REGISTRATION_ENABLED=true`; caso contrário, responde 403. Papel padrão INVESTIDOR. |
| GET | `/users` | ADMIN |
| PATCH | `/users/:id` | ADMIN |
| PATCH | `/users/:id/password` | ADMIN |
| DELETE | `/users/:id` | ADMIN |
| GET | `/properties` | JWT — qualquer papel |
| POST | `/properties/import/caixa/text` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:id` | JWT — qualquer papel |
| POST | `/properties` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/properties/:id` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/properties/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/acquisitions` | JWT — qualquer papel |
| GET | `/acquisitions/:id` | JWT — qualquer papel |
| POST | `/acquisitions` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/acquisitions/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/expenses` | JWT — qualquer papel |
| POST | `/expenses` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/expenses/:id/status` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/expenses/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/renovations` | JWT — qualquer papel |
| POST | `/renovations` | JWT — ADMIN ou INVESTIDOR |
| GET | `/auctions` | JWT — qualquer papel |
| POST | `/auctions` | JWT — ADMIN ou INVESTIDOR |
| GET | `/sales` | JWT — qualquer papel |
| POST | `/sales` | JWT — ADMIN ou INVESTIDOR |
| GET | `/dashboard` | JWT — qualquer papel |
| GET | `/reports/profit` | JWT — qualquer papel |
| GET | `/reports/expenses` | JWT — qualquer papel |
| GET | `/reports/profit.csv` | JWT — qualquer papel |
| GET | `/properties/:propertyId/checklist` | JWT — qualquer papel |
| POST | `/properties/:propertyId/checklist/items` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/checklist/items/:itemId` | JWT — ADMIN ou INVESTIDOR |
| GET | `/partners` | JWT — qualquer papel |
| POST | `/partners` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/partners/:id` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/partners/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:propertyId/documents` | JWT — qualquer papel; temporariamente indisponível (503) |
| POST | `/properties/:propertyId/documents` | JWT — ADMIN ou INVESTIDOR; temporariamente indisponível (503) |
| GET | `/documents/:id/download` | JWT — qualquer papel; temporariamente indisponível (503) |
| PATCH | `/documents/:id` | JWT — ADMIN ou INVESTIDOR; temporariamente indisponível (503) |
| DELETE | `/documents/:id` | JWT — ADMIN ou INVESTIDOR; temporariamente indisponível (503) |
| GET | `/properties/:propertyId/events` | JWT — qualquer papel |
| POST | `/properties/:propertyId/events` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:propertyId/financial` | JWT — qualquer papel |
| GET | `/properties/:propertyId/possession` | JWT — qualquer papel |
| POST | `/properties/:propertyId/possession` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/possession/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:propertyId/regularization` | JWT — qualquer papel |
| POST | `/properties/:propertyId/regularization` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/regularization/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:propertyId/regularization/tasks` | JWT — qualquer papel |
| POST | `/properties/:propertyId/regularization/tasks` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/regularization/tasks/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/properties/:propertyId/scenarios` | JWT — qualquer papel |
| POST | `/properties/:propertyId/scenarios` | JWT — ADMIN ou INVESTIDOR |
| PATCH | `/scenarios/:id` | JWT — ADMIN ou INVESTIDOR |
| DELETE | `/scenarios/:id` | JWT — ADMIN ou INVESTIDOR |
| GET | `/docs` | Swagger público |

O `ServeStaticModule` também publica os arquivos presentes em `backend/public`. O estado de produção/HML não foi confirmado remotamente. A configuração NestJS não tem isolamento de recursos por usuário no modelo; não se deve inferir propriedade individual a partir do `sub` ou do autor de eventos.

## Correções e testes deste bloco

- As rotas de administração de usuários NestJS foram protegidas por `AdminGuard`, que consulta papel e estado ativo atuais no banco.
- A validação Go de JWT passou a validar também `iat` futuro. Foram acrescentados testes de claims obrigatórias, expiração, assinatura inválida, algoritmo não permitido e payload adulterado.
- Foram adicionados testes de acesso anônimo a atualização de imóvel e download de documento, token inválido e tentativa de INVESTIDOR alterar o próprio papel ou promover outro usuário.
- `CONSULTA` agora é somente leitura nos guards Go e NestJS, usando o papel atual do banco. No Go, um teste percorre as rotas de escrita registradas; o GET de checklist é testado sem inicialização de dados.
- No NestJS, cadastro público passou a exigir habilitação explícita, e o guard consulta estado ativo, papel atual e versão de sessão.
- Na interface React, `CONSULTA` tem ações de escrita ocultas e visualização de dados operacionais em modo de leitura. As telas globais de compras e vendas continham apenas formulários e não exibem listagem para esse papel; os dados disponíveis podem ser consultados por imóvel.
- Os testes usam stores falsos, JWTs de teste e diretório temporário. Nenhum banco de produção ou dado real foi usado.

## Pontos para definição de negócio e riscos restantes

1. **`CONSULTA`:** a autorização de escrita é verificada no backend; a interface oculta ações de escrita, mas o papel exibido no cliente não é uma fronteira de segurança.
2. **Compartilhamento de imóveis:** confirmar se a carteira inteira é compartilhada por todos os investidores ou se há uma relação de titularidade/participação. O modelo atual não permite implementar isolamento seguro por usuário sem uma regra e uma relação de dados explícitas.
3. **Runtime NestJS:** o inventário local indica uso em HML/local, mas os arquivos de deployment são proposta e o runtime real não foi verificado. O acesso compartilhado a documentos permanece dependente de definição de negócio.
4. **Sessões:** tokens anteriores à alteração para `session_version` exigem novo login. A migration e os runtimes precisam de implantação coordenada.
5. `JWT_SECRET` é obrigatório no Go, mas o código não impõe comprimento/entropia mínima. O valor deve ser provisionado com alta entropia no ambiente; nenhum valor foi lido ou registrado nesta auditoria.
6. Ambos os runtimes dependem do gatilho de banco para incrementar a versão. Não desative o gatilho nem use um escritor que o ignore.
7. Não há teste automatizado de cada rota NestJS em servidor HTTP real; os testes de guard cobrem métodos e papéis com dependências simuladas.
8. Não foi criado teste de acesso negado entre investidores para imóveis/documentos: a relação de propriedade/compartilhamento ainda não está definida no modelo.
9. Os controles operacionais e suas limitações estão descritos na seção Bloco 2 abaixo. Health/readiness e `GIN_MODE` não foram aprovados nesta revisão.
10. A interface foi testada por renderização React com dados simulados; a validação em navegador real não foi concluída. A aceitação cruzada de tokens emitidos por Go e NestJS também não foi testada ponta a ponta.

## Bloco 2 — segurança operacional

### CORS e headers

- Go e NestJS permitem a origem `https://controlefacil.bragancasystems.com.br`, métodos `GET`, `POST`, `PATCH`, `DELETE` e `OPTIONS` e headers `Authorization` e `Content-Type`, sem credenciais CORS. Preflight de origem não autorizada não recebe permissão CORS.
- `CORS_ADDITIONAL_ORIGINS` aceita uma lista de origens explícitas separadas por vírgula **somente com `APP_ENV=local`**. Valores inválidos ou essa variável preenchida em outro ambiente impedem a inicialização. Não usar wildcard.
- As APIs aplicam `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy` e CSP `frame-ancestors 'none'`; `Strict-Transport-Security` é emitido quando `APP_ENV=prd`. A proposta local Nginx aplica os mesmos headers e uma CSP adicional à SPA, permitindo as fontes Google usadas pela aplicação e estilos inline necessários. O Nginx suprime os headers equivalentes vindos da API para evitar duplicação. A configuração efetiva do Caddy não foi acessada e não deve acrescentar políticas conflitantes sem validação.
- A sintaxe e os headers da proposta Nginx foram testados em container sem rede; a CSP ainda precisa ser exercitada com o frontend real em navegador, incluindo pré-visualização de documentos. Não presumir compatibilidade visual completa.

### Login e proxy

- Cada processo Go ou NestJS limita **todas** as tentativas de login, independentemente do resultado, a 50 por IP e 10 por conta em janelas de dez minutos. Ao exceder, retorna HTTP 429 com `Retry-After`. A conta inexistente usa o mesmo controle e resposta de credenciais inválidas; é feita uma comparação bcrypt fictícia para reduzir diferenças de tempo. O bloqueio expira automaticamente.
- O estado é mantido em memória, com no máximo 20.000 chaves e descarte periódico. Ele não é compartilhado entre instâncias ou runtimes, é reiniciado com o processo e pode ser esgotado por abuso; o limite por conta também permite bloqueio temporário intencional de outra pessoa. Esses limites não substituem controles de borda ou armazenamento distribuído quando houver múltiplas réplicas.
- `TRUSTED_PROXIES` aceita IPs ou CIDRs explícitos separados por vírgula; vazio significa que nenhum endereço encaminhado é confiável. Redes abrangendo todos os endereços não são aceitas. Não há confiança automática em `X-Forwarded-For`.
- A configuração local proposta tem Caddy → Nginx → API; o Nginx atual não estabelece uma cadeia validada que substitua cabeçalhos de IP enviados pelo cliente. **Não preencher `TRUSTED_PROXIES` em produção até validar toda a cadeia**, identificar IPs/CIDRs reais e configurar cada proxy confiável para remover ou substituir cabeçalhos forjados. Enquanto isso, a API pode enxergar apenas o IP do proxy e aplicar o limite de IP a vários usuários juntos. Isso é pendência para implantação, não uma verificação da infraestrutura real.

### Documentos

- No Go, novos uploads aceitam apenas PDF (`.pdf`), JPEG (`.jpg`/`.jpeg`) e PNG (`.png`), com MIME declarado e assinatura inicial compatíveis e tamanho inferior a 25 MiB. O nome de disco é gerado, preservando `properties/{propertyUUID}/documents/{diskName}`. O frontend informa os formatos; a validação é feita no backend.
- No Go, downloads e exclusões exigem autenticação e seguem os papéis existentes. O caminho salvo deve corresponder ao imóvel do próprio registro; não se presume propriedade individual entre investidores. O Go usa `os.Root` para confinar o acesso.
- No Go, para arquivos antigos, tipos e extensões fora da lista segura são retornados como `application/octet-stream`, reduzindo o risco de conteúdo ativo ser exibido na pré-visualização por blob. O conteúdo original não é modificado.
- A verificação de assinatura **não é antivírus nem valida integralmente o formato**: arquivos poliglotas ou maliciosos com assinatura válida ainda podem passar. Os arquivos são servidos como anexo com `nosniff`. A verificação anterior de links do NestJS não é atômica contra troca concorrente de diretórios; a contenção descrita abaixo não corrige essa corrida.
- Nenhum arquivo existente foi alterado. No Go, registros antigos cujo caminho não corresponda ao imóvel serão recusados; é necessário inventariá-los e definir uma correção segura antes da implantação, sem apagá-los.

#### Uso do NestJS e proposta para documentos

- Os scripts versionados iniciam NestJS na HML local e o mantêm como opção de rollback para PRD local: [`start-hml.cmd`](../scripts/start-hml.cmd), [`start-local-environments.cmd`](../scripts/start-local-environments.cmd) e [`start-prd-nestjs.cmd`](../scripts/start-prd-nestjs.cmd). São evidências de uso previsto, não confirmação de processos em execução ou de uso na VPS.
- A composição proposta para a VPS seleciona Go; não há evidência suficiente para determinar o runtime efetivamente usado em produção. Não se pode classificar NestJS como legado ou afirmar que não é usado em produção.
- O [`AppModule`](../backend/src/app.module.ts) importa `DocumentsModule`. As cinco rotas permanecem registradas, mas, após o `JwtGuard`, um guard retorna **503** antes do interceptor de upload e de acesso aos arquivos. Cada método público de `DocumentsService` também recusa chamadas internas com 503 antes de banco ou filesystem. Sem autenticação retorna 401; escrita por `CONSULTA` continua retornando 403. Não existe variável para habilitar documentos: a contenção é incondicional em todos os ambientes.
- Durante rollback para NestJS, listagem, upload, download, edição e exclusão pela API ficam indisponíveis. O Go continua operando normalmente. O código vulnerável foi preservado, mas está inacessível pelos métodos públicos bloqueados; não foi corrigido e a segurança de documentos no NestJS **não está aprovada**.
- O Go confina operações de arquivos com `os.Root` e mantém a validação de caminho e de formatos descrita acima. Isso não verifica integralmente o conteúdo dos arquivos, não é antivírus e não resolve a regra de compartilhamento entre investidores.
- **Publicação estática é uma pendência independente:** `ServeStaticModule` publica `backend/public` sem `JwtGuard`. O exemplo usa `UPLOAD_DIR=uploads`, resolvido em relação ao diretório de trabalho, e o launcher de rollback parte da raiz do projeto; no padrão documentado, isso aponta para `uploads` na raiz, fora de `backend/public`. O diretório local `backend/uploads` também estava fora de `public` na inspeção, e nenhum link simbólico foi encontrado dentro de `public` naquele momento. Isso não verifica configurações reais, aliases em outros ambientes, montagens ou alterações posteriores.
- Testes locais com arquivos sintéticos confirmaram que um arquivo dentro de `public`, inclusive acessado por um link para fora, pode ser servido sem autenticação. Portanto, **o bloqueio das cinco rotas não garante proteção integral** se documentos forem publicados diretamente. Antes de rollback ou implantação, verificar a configuração efetiva, montagens e links sem expor ou alterar dados; não publicar uploads no diretório estático. O script [`copy-frontend.js`](../scripts/copy-frontend.js) remove e recria `backend/public`, portanto não deve ser executado se houver documentos ali.
- Se uploads estiverem publicados, avaliar servir o frontend a partir de um artefato estático isolado e somente leitura, contendo apenas arquivos de build conhecidos e sem mounts, hardlinks ou links para uploads; manter o armazenamento de documentos existente separado. Verificar também todos os caminhos no proxy e testar acesso direto, aliases e atualizações concorrentes. Um bloqueio apenas por prefixo de URL não cobre links ou caminhos alternativos. Essa é uma proposta, não uma correção implantada; não alterar armazenamento ou publicação sem plano e autorização.
- **Alternativa Linux:** investigar uma implementação com descritores de diretório e resolução confinada, por exemplo `openat2` com restrições de resolução, incluindo criação, streaming e exclusão relativos aos descritores. Ubuntu 22.04 normalmente usa kernel compatível, mas kernel e políticas seccomp são os do host do Docker e precisam ser verificados. A API disponível no Node não fornece diretamente essas operações; seria necessário um componente apropriado. Windows precisaria de outra implementação ou falha segura, com impacto na HML local.
- **Alternativa nativa multiplataforma:** avaliar componente de filesystem que ofereça operações relativas a diretórios e resistência a links e corridas em Linux e Windows; não se presume que uma biblioteca específica satisfaça esses requisitos. Exige revisão de segurança, binários ou toolchains para cada plataforma, imagens Docker e de CI compatíveis, manutenção, testes e atualização de dependências. Nenhuma dependência foi escolhida ou adicionada.
- Ambas as alternativas exigem preservar o layout e os volumes, fazer download a partir de um arquivo já aberto em vez de reabrir um caminho, tratar limpeza em falhas e testar corridas, links e renomeações concorrentes nos dois sistemas. Outra possibilidade operacional é encaminhar documentos para Go, sujeita à decisão sobre topologia, autenticação e disponibilidade.
- **Solução definitiva pendente:** confirmar os ambientes que realmente usam NestJS e avaliar um serviço de documentos Go independente, com `os.Root`, autenticação entre serviços e acesso privado ao volume. Aprovar arquitetura, compatibilidade e implantação antes de remover a contenção; ela não foi implantada nem representa uma correção definitiva.

### Entradas e estado da revisão

- O Go limita a 1 MiB corpos não multipart das rotas comuns, e a rota de upload aplica seu limite próprio. Despesas, reformas, leilões e vendas passam a validar campos, UUIDs, datas e valores monetários e a rejeitar campos desconhecidos. No NestJS, DTOs validam essas operações e a persistência usa listas explícitas de campos; transformações de datas e valores rejeitam booleanos. Campos não permitidos em DTOs NestJS são removidos pelo `ValidationPipe` existente.
- O logger HTTP Go omite a query string, para não registrar valores sensíveis enviados indevidamente na URL. Não são registrados corpos, senhas ou tokens pelo controle de login.
- Senhas novas ou alteradas exigem pelo menos oito caracteres e no máximo 72 bytes, evitando truncamento bcrypt. Consultas Go examinadas usam parâmetros para valores; serviços NestJS examinados usam Prisma. Um teste contra PostgreSQL 17 descartável confirmou que um payload semelhante a SQL injection no filtro de cidade Go não altera a consulta. Isso não comprova a segurança de todas as demais consultas ou do NestJS.
- A revisão de entrada não comprovou exaustivamente todos os endpoints, inclusive IDs de rota, paginação e limites de texto em todos os DTOs. Não há evidência suficiente para considerar integralmente auditadas todas as entradas da API.

### Antes de qualquer implantação

1. Revisar a configuração efetiva de Caddy/Nginx e os IPs confiáveis, testar cabeçalhos forjados e evitar bloqueio conjunto por IP do proxy.
2. Validar CSP e fluxos completos do React em navegador real; conferir que o Caddy não duplica ou contradiz headers.
3. Inventariar formatos e caminhos de documentos existentes; validar a restrição de novos formatos e resolver os riscos de conteúdo malicioso, links e corrida no NestJS.
4. Concluir auditoria e testes de entradas de todos os endpoints, ampliando os testes de SQL injection em banco descartável para além do filtro de cidade Go.
5. Planejar separadamente a migration de `session_version` do Bloco 1, seus efeitos em sessões e rollback. Nenhuma migration foi aplicada em produção nesta etapa.
