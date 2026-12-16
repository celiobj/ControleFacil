# Preparação local da VPS

Estes arquivos são uma proposta, não uma autorização para aplicá-los. A
capacidade sob pico e a configuração efetiva do Caddy ainda não foram
confirmadas. A Bragança Tech e seus dados devem permanecer intactos. Não
executar comandos remotos, criar recursos, conectar a PRD/HML ou mudar DNS
sem autorização específica para cada etapa.

## Arquivos e isolamento

- `compose.yaml` cria um projeto independente com PostgreSQL 17, API Go e
  Nginx/frontend, redes e volumes próprios. Não publica portas do host. Os
  serviços `api` e `web` pertencem ao perfil `app`, que não deve ser iniciado
  enquanto o banco e os uploads não estiverem preparados e autorizados.
- `backend-go/Dockerfile` usa a pasta Prisma como contexto de build adicional;
  inclui os executáveis de API e migração e mantém os uploads em volume. A API
  não aplica migrações automaticamente. Seu worker altera o banco ao iniciar.
- `frontend/Dockerfile` constrói o modo `vps`, com `/api` na mesma origem,
  sem carregar arquivos `.env` locais. O Nginx remove `/api/` ao enviar para a
  API, retorna 404 para `/api` e dá fallback SPA. O limite do corpo permite
  o limite de arquivo da API de menos de 25 MiB e a sobrecarga multipart.
- `braganca-caddy-network.overlay.yaml` é um overlay **para combinar** com os
  arquivos reais da Bragança Tech, não um Compose independente. Ele conecta
  somente o Caddy à rede `controlefacil_edge`; o banco e a API ficam na rede
  privada. O nome da rede pode ser alterado em ambos os arquivos com
  `CONTROLE_EDGE_NETWORK`. Confirme se o serviço real se chama `caddy` e se não
  há colisão de nome de rede, projeto, alias ou volumes antes de sua aplicação.
- `controlefacil.Caddyfile` é um bloco separado para incorporar à configuração
  existente após confirmar o método efetivo de carregamento. Ele não substitui
  o Caddyfile existente e não inicia outro proxy. O HTTPS é provido pelo Caddy
  existente, desde que DNS, portas e ACME estejam corretos.

O bloco Caddy **nega por padrão** conexões externas: apenas endereços loopback
estão na lista. Antes de um teste remoto, substituir deliberadamente a lista
por IPs ou rede VPN autorizados, verificar origem real e proxies confiáveis e
testar clientes permitidos e negados em IPv4 e IPv6. Não confiar em cabeçalhos
fornecidos pelo cliente. Também verificar acesso direto ao Nginx por outras
redes ou pelo host. A publicação pública continua bloqueada até validar os
controles de segurança e a cadeia de proxies. As alterações locais de
autorização, CORS e limite de login não foram implantadas nem verificadas na
infraestrutura real; consulte `docs/SECURITY_PERMISSIONS.md`.

## Variáveis e banco

Injetar por mecanismo seguro, sem registrá-las em comandos, relatórios ou Git:
`CONTROLE_POSTGRES_ADMIN_PASSWORD`, `CONTROLE_DATABASE_URL` e
`CONTROLE_JWT_SECRET`. O Compose não define credenciais padrão. A URL deve
apontar para `database:5432` e para um papel **próprio de aplicação**, não
para `controle_admin`, que é o superusuário inicial do container. Criar e
conceder somente os privilégios necessários a esse papel após autorização,
usando um procedimento protegido. Definir separadamente o proprietário ou
papel de restauração/migração e testar grants, sequências e rollback. Nunca
reutilizar senha, usuário, banco ou volume da Bragança Tech.

O volume de uploads é inicializado para UID/GID 65532; arquivos restaurados
devem ter propriedade e permissões compatíveis, sem links ou traversal. As
imagens e ferramentas devem ser compatíveis com o servidor de origem,
extensões e schema; confirme versões, locale, capacidade e backups antes de
restaurar. O runner Go lê o histórico Prisma e pode aplicar migrações
pendentes: **não executá-lo em dados persistentes sem autorização específica**.

## Validação antes de aplicação

Em Docker local descartável, com valores sintéticos e sem PRD/HML:

1. Construir as imagens e verificar o layout Prisma, UID e volume de uploads.
   Usar nomes de projeto/rede/volumes de teste que não conflitem com serviços
   existentes, com `-p` e `CONTROLE_EDGE_NETWORK` exclusivos para o teste.
2. Em banco e uploads descartáveis, aplicar as migrações explicitamente,
   provisionar o papel da API, iniciar o perfil `app` e conferir `/api/users`
   sem token, login, refresh da SPA, upload/download e erro em `/api`.
3. Validar o bloco Caddy junto de uma cópia sanitizada da configuração real,
   testar TLS, acesso permitido e negado, conexões diretas e o site existente.
   Validar também o Compose combinado sem exibir configuração expandida ou
   segredos. Não executar `docker compose config` sem `--quiet`.
4. Medir memória, CPU e disco em repouso e pico, build, backup e restauração.
   Caso não haja margem suficiente, construir imagens fora da VPS ou ajustar
   recursos antes de planejar a publicação.

A rede externa precisa existir antes de combinar o overlay com o Compose da
Bragança Tech. Alterar redes do serviço Caddy pode exigir recriação e causar
interrupção: somente após plano de manutenção e autorização específica,
backup da configuração efetiva, validação prévia e rollback ensaiado. Não
assumir que um reload ou mudança de rede será transparente.

## Dados, corte e rollback

O procedimento de transferência em
[`../../backend-go/migrations/vps-preparacao-teste.md`](../../backend-go/migrations/vps-preparacao-teste.md)
exige autorização explícita para cada backup, cópia e restauração. Congelar
escritas e uploads, inclusive o worker, e comparar schema, dados e arquivos
antes de qualquer corte. Nenhum seed ou teste exploratório deve atingir PRD
ou HML.

Antes de qualquer alteração remota, guardar fora da VPS uma cópia protegida
da configuração de proxy e dos artefatos anteriores, sem expor segredos.
Preparar um artefato Linux versionado do NestJS com o mesmo schema, JWT e
uploads; o launcher Windows não é adequado à VPS. Para reverter uma mudança de
proxy, restaurar a configuração anterior e remover o overlay somente após
validar a forma segura de recarga/recriação; verificar a Bragança Tech.
Preservar os volumes, backups e ambiente anterior. Não usar `down -v`.

Para reverter o backend, congelar gravações e worker, confirmar compatibilidade
do banco e arquivos, trocar o upstream para NestJS e validar antes de liberar
as gravações. Após gravações no destino, não retornar à origem antiga sem
reconciliação autorizada; restaurar banco e arquivos do mesmo ponto consistente
somente após avaliar perda de dados.
