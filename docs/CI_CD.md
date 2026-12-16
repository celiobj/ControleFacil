# CI e publicação de imagens

## Fluxo

O desenvolvimento acontece em `secondVersionGO`, com pull request (PR) para
`main`. O workflow [CI e publicacao de imagens](../.github/workflows/ci-cd.yml)
é acionado para PRs destinados a `main`, inclusive quando abertos,
atualizados, reabertos, editados ou fechados.

Para PRs abertos, a CI testa o commit de merge temporário gerado pelo GitHub.
Quando um PR é fechado com merge, os mesmos jobs voltam a executar sobre
`pull_request.merge_commit_sha`: o commit efetivamente integrado. Se esse SHA
estiver ausente ou for inválido, a preparação falha, sem selecionar outro
commit. Um PR fechado sem merge não inicia as validações nem publica imagens.

Os jobs de validação são:

| Verificação | Comandos e escopo |
| --- | --- |
| `Go - testes e vet` | Go da versão indicada em `backend-go/go.mod`, `go mod download`, `go test ./... -count=1` e `go vet ./...`. |
| `NestJS - testes e build` | Node.js 22, `npm ci`, `npm run prisma:generate`, `npm test` e `npm run build` em `backend`. |
| `Frontend - testes e build` | Node.js 22, `npm ci`, `node --test src/*.test.js` e `npm run build -- --mode vps` em `frontend`. |
| `Docker - verificacao e build` | Buildx verifica os dois Dockerfiles e constrói as imagens sem publicação. |

O frontend não possui script `test` no `package.json`; a CI executa diretamente
os arquivos de teste JavaScript existentes. A cobertura não equivale a testes
completos de navegador ou ponta a ponta. Os testes NestJS atuais usam
dependências simuladas e não precisam de um banco externo.

O job Go cria um PostgreSQL 17 descartável no runner. Suas credenciais são
exclusivamente de teste, e `GO_TEST_DATABASE_URL` aponta para localhost e um
banco cujo nome contém `test`. Os testes de integração aplicam migrations
somente nesse banco temporário, nunca em produção.

O Dockerfile Go usa `backend-go` como contexto e recebe
`backend/prisma/migrations` como contexto adicional `migrations`. A imagem do
frontend usa seu Dockerfile existente e o modo `vps`. Ambas são construídas
para `linux/amd64`. Não é criada imagem de produção do NestJS.

## Publicação no GHCR

O job `Publicar imagens GHCR` só executa quando o evento é `closed`, o PR tem
`merged == true`, o destino é `main` e **todos** os jobs de validação
terminaram com sucesso. Um push direto não dispara esse workflow. PRs abertos,
atualizados, fechados sem merge ou direcionados a outras branches não
publicam imagens.

Após o merge, são construídas e publicadas:

```text
ghcr.io/celiobj/controlefacil-api:<SHA-completo>
ghcr.io/celiobj/controlefacil-web:<SHA-completo>
```

O SHA completo é o commit integrado e validado; também é gravado na label OCI
`org.opencontainers.image.revision`. A tag `latest` é atribuída quando, no
início do job de publicação, a ponta de `main` ainda coincide com esse commit.
Publicações são serializadas, com até 100 jobs na fila, para reduzir corridas
entre execuções. A ordem da fila é a de chegada dos jobs, não necessariamente
a dos merges.

`latest` é uma conveniência, não uma garantia de que o commit continue sendo
a ponta atual: `main` pode avançar durante o build, ou a validação/publicação
mais recente pode falhar. A publicação das duas imagens não é atômica; uma
falha pode deixar apenas uma atualizada. Confira as duas tags de SHA antes de
usá-las juntas e consulte o resultado do job. Se necessário, reexecute os jobs
com falha no GitHub Actions. A publicação não implica deploy.

O workflow usa `GITHUB_TOKEN`, Buildx, Docker Metadata Action e Docker Build
Push Action. Não há SSH, acesso à VPS ou etapa de deploy. O workflow manual
[vps-test-images.yml](../.github/workflows/vps-test-images.yml) continua
independente e preservado.

## Configuração no GitHub

1. Habilite GitHub Actions no repositório e permita as actions fixadas pelo
   workflow. Em **Settings → Actions → General**, confira a política de
   permissões de workflow; o job de publicação solicita `packages: write`
   e os demais apenas `contents: read`.
2. Confira em **Packages** se o `GITHUB_TOKEN` do repositório pode criar e
   escrever nos pacotes. Para pacotes GHCR já existentes, confira também o
   vínculo e o acesso do repositório nas configurações de cada pacote. Ajuste
   a visibilidade dos pacotes conforme necessário.
3. Configure uma ruleset ou proteção para `main`: exigir PR, aprovações
   apropriadas e checks obrigatórios; restringir push direto e bypass quando
   disponível. Depois da primeira execução, selecione os checks `Identificar
   revisao`, `Go - testes e vet`, `NestJS - testes e build`, `Frontend -
   testes e build` e `Docker - verificacao e build`. O job de publicação é
   posterior ao merge e não deve ser exigido para aprová-lo.
4. Revise alterações em workflows e Dockerfiles no PR, especialmente porque
   o conteúdo do PR determina o que será executado durante a CI.

Essas configurações são manuais: adicionar os arquivos ao repositório não
ativa proteção de branch nem concede permissões automaticamente. O workflow
deve estar integrado à `main` para ser usado após o merge.

PRs de forks e do Dependabot podem receber token somente de leitura; nesse
caso a publicação com `packages: write` pode falhar. A documentação do GitHub
também ressalva payload vazio para PRs mesclados ou de forks, embora apresente
o padrão `pull_request.merged` para esse evento. Valide o fluxo real no
repositório antes de depender dele: se os dados necessários não estiverem
disponíveis, o job não publicará. Não se usa `pull_request_target` para
executar código de PR com privilégios elevados.

## Localizar e baixar imagens

As imagens ficam na seção **Packages** do repositório ou do perfil `celiobj`.
Para pacotes privados é necessário autenticar o Docker no GHCR com uma
credencial de leitura autorizada, sem colocá-la no histórico de comandos.
Após a autenticação, substitua `<SHA-completo>` pelo SHA publicado:

```sh
docker pull ghcr.io/celiobj/controlefacil-api:<SHA-completo>
docker pull ghcr.io/celiobj/controlefacil-web:<SHA-completo>
docker image inspect ghcr.io/celiobj/controlefacil-api:<SHA-completo> \
  --format '{{ index .Config.Labels "org.opencontainers.image.revision" }}'
docker image inspect ghcr.io/celiobj/controlefacil-web:<SHA-completo> \
  --format '{{ index .Config.Labels "org.opencontainers.image.revision" }}'
```

As tags `latest` também podem ser baixadas, observadas as limitações acima.
Consulte a aba **Actions** e o PR correspondente para identificar a execução
que validou e publicou um SHA.

## Antes de um futuro deploy automatizado

Definir separadamente aprovação humana e ambiente protegido, uso de imagens
por digest ou SHA, gestão de credenciais, backup, plano de migrations e
rollback, health checks e recuperação de falhas. Validar o impacto sobre o
Caddy compartilhado e os demais serviços. Nada disso é executado por esta
esteira; a VPS e seus volumes permanecem fora do fluxo.
