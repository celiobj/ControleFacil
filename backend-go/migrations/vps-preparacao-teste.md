# Preparação de teste no VPS

## Limites e evidências

Atualização: na verificação de leitura informada pelo usuário, os cinco
containers da Bragança Tech estavam ativos; o Nginx estava em loopback e o
proxy atendia 80/443. O Caddyfile consultado continha os domínios principal e
`www`, mas a configuração efetivamente carregada continua pendente de
confirmação. O subdomínio `controlefacil.bragancasystems.com.br` recebeu
respostas autoritativas NXDOMAIN. A amostra de recursos não comprova capacidade
sob pico. Os arquivos preparados para revisão local estão em
[`../../deployment/vps/`](../../deployment/vps/README.md); nada foi aplicado
à VPS.

Esta etapa não autoriza acesso ao banco PRD ou HML, cópia de dados reais,
alteração de DNS/firewall, `.env.production` ou início de serviços no VPS.
Não armazenar segredos em comandos, relatórios, Git ou logs. O acesso SSH
somente de leitura ao VPS ainda precisa de um destino e identidade confirmados;
sem ele, não é possível afirmar que a infraestrutura remota está inalterada.

No repositório Braganca Tech, o Compose **descreve** PostgreSQL 17 privado em
rede Docker, Nginx em loopback e um overlay com Caddy em 80/443. O relatório
histórico da fase 10 registrou que a implantação, DNS e HTTPS ainda não haviam
sido executados naquela fase. Uma consulta DNS local retornou um registro A para
o domínio principal; as consultas A dos dois subdomínios falharam. Essa falha
não distingue NXDOMAIN de falha do resolvedor e não demonstra o estado do VPS.

Para confirmar o estado, obter autorização e identidade do host por canal seguro
e, sem ler conteúdos de `.env` nem divulgar endereços/segredos, inspecionar
somente: sistema e versões, serviços e portas de escuta, containers/imagens e
respectivos binds/redes, presença (não conteúdo) da configuração de produção,
configurações efetivamente carregadas por Caddy/Nginx, e existência/versão de
PostgreSQL. Não executar `docker compose config`, que pode revelar segredos.
Comparar a propriedade das portas 80/443 e a configuração do proxy antes de
qualquer projeto adicional. Inspecionar DNS A e AAAA por resolvedores
autoritativos; identificar registros existentes e possíveis wildcards.

## Arquitetura proposta, ainda não implantada

* Um único proxy de borda existente controla 80/443 e HTTPS para os sites
  Braganca Tech, `controle-teste.bragancasystems.com.br` e depois
  `controle.bragancasystems.com.br`. Não iniciar outro Caddy/Nginx concorrente.
  Configuração e rede efetivas dependem da inspeção remota.
* Roteamento por hostname para frontend estático com fallback SPA e `/api/`
  para Go privado. Remover o prefixo `/api` no proxy: as rotas Go começam em
  `/auth`, `/users`, `/properties` etc. Garantir que `/api` sem barra não
  caia no fallback SPA. Definir limites de upload e timeouts adequados.
* O modo de build `vps` usa `/api` na mesma origem; o Nginx encaminha `/api/`
  ao Go sem o prefixo e responde 404 para `/api` sem barra. Para gerar o
  frontend localmente, executar `npm run build --prefix frontend -- --mode vps`.
  Os modos locais PRD e HML mantêm os destinos existentes. Testar futuramente
  refresh SPA, login, chamadas e download, inclusive sem mixed content.
* API e PostgreSQL sem publicação de portas públicas; rede interna dedicada,
  banco e usuário próprios do Controle Fácil, upload persistente e permissão
  mínima. Se PostgreSQL 17 for compartilhado, isolar banco, papéis, backups e
  privilégios; não reutilizar nem substituir o volume Braganca Tech. Avaliar
  conectividade interna, recursos, extensão/locale e política de rede do host.
  O runner de migrações precisa dos arquivos Prisma no layout esperado.
* No teste, acesso **fail-closed** por VPN privada ou allowlist de IPs
  controlada no proxy de borda, em todas as rotas e métodos, antes de
  disponibilizar o hostname. Validar um cliente permitido e outro negado,
  IPv4 e IPv6, além de conexões diretas aos proxies internos. Usar IP real da
  conexão ou configurar proxies confiáveis explicitamente; nunca confiar em
  `X-Forwarded-For` fornecido pelo cliente. Considerar IPs dinâmicos e acesso
  pelo túnel VPN. TLS/ACME e desafios precisam continuar funcionando.
* A autenticação existente não substitui esse bloqueio: há registro público,
  CORS permissivo e autorização ainda pendente de reforço. O acesso definitivo
  público depende de revisão e reforço explícitos, não apenas de trocar DNS.
  Uma cópia de dados reais no teste continua sendo sensível.

## Ensaio descartável

Pré-requisitos: PowerShell, binários PostgreSQL **16** e **17** completos para
Windows, Node.js. O ensaio cria dois clusters novos com autenticação local
descartável, portas loopback efêmeras, banco `transfer_test`, uploads sintéticos
e arquivos temporários; não recebe URL ou caminho de dados existentes. Aplica
as migrações Prisma do repositório no banco 16, registra seus checksums, usa
`pg_dump` 17 em formato custom e restaura com `pg_restore` 17 no banco 17.
Compara contagens e SHA-256 de linhas e sequências, histórico e metadados,
além do caminho, tamanho e SHA-256 do arquivo sintético. Ao finalizar, encerra
somente os clusters que criou e remove seu diretório temporário. Se a limpeza
falhar, deixa os arquivos para inspeção e informa erro.

```powershell
.\scripts\test-vps-transfer.ps1 -Postgres16Bin <bin-16> -Postgres17Bin <bin-17>
node --test scripts\verify-upload-copy.test.cjs
```

O ensaio demonstra a compatibilidade das ferramentas e do schema versionado,
não garante a compatibilidade de extensões, permissões, conteúdo ou arquivos
reais. A conferência de hash de linhas agrega cada tabela em memória: para
tabelas grandes, medir previamente e adaptar para processamento por lotes;
nunca omitir tabelas silenciosamente. O snapshot inclui tabelas comuns e
sequências de schemas de usuário, não substitui inventário de views, funções,
extensões, large objects, roles, grants ou políticas.

Resultado do ensaio em 09/12/2026: PostgreSQL 16.11 para 17.7 passou com
18 entradas de tabelas/sequências, 23 migrações Prisma e documento sintético.
O teste do verificador também passou para cópia idêntica, conteúdo alterado,
referência ausente e tentativa de traversal. Os dois clusters descartáveis
foram encerrados e seus dados removidos.

## Procedimento proposto para a cópia final — NÃO EXECUTADO

Executar cada operação somente após autorização específica. Não usar os bancos
ou o diretório do Braganca Tech como destino. Antes, confirmar origem, destino,
versões, extensão, espaço livre, codificação, locale/collation e fuso; validar
compatibilidade de extensões e permissões, além de nomes e caminhos válidos em
Linux, diferenças de caixa e Unicode. O dump pode executar código ao restaurar:
revisar objetos da origem confiável. `pg_dump` de uma versão não exporta
servidores mais novos; usar cliente 17 para origem 16 e `pg_restore` 17.

1. Criar e testar backups **separados** da origem e do destino: dump completo,
   inventário de roles/grants/objetos globais, arquivos de upload, configuração
   e versões de aplicação. Criptografar em trânsito e em repouso, restringir
   acesso, manter cópia externa ao VPS, retenção e restauração periódica
   testada. Registrar RPO/RTO e espaço necessários.
2. Agendar janela; colocar aplicação em manutenção e bloquear todas as
   gravações, inclusive uploads/exclusões, jobs e o worker Go de cancelamento
   periódico. Esperar transações e uploads ativos terminarem. Manter congelado
   até a validação e decisão de corte/rollback. Um snapshot consistente do
   `pg_dump` sozinho **não** sincroniza os arquivos.
3. Com credenciais fornecidas por mecanismo seguro do PostgreSQL (por exemplo,
   `PGPASSFILE` protegido), parâmetros de conexão confirmados fora do histórico
   do shell e diretório de trabalho criptografado, executar o equivalente:

   ```text
   pg_dump --format=custom --no-owner --no-acl --file=<arquivo-protegido> --dbname=<banco-origem>
   psql -X -q -A -t --dbname=<banco-origem> --file=scripts/transfer-db-snapshot.sql --output=<snapshot-origem>
   ```

   Os placeholders não são valores reais. Definir host, porta e usuário
   explicitamente de forma segura; verificar a identidade do servidor antes
   de cada comando. O snapshot cria somente uma tabela temporária na sessão,
   mas ainda requer permissão para objetos temporários e autorização explícita
   para conectar ao PRD. Capturar avisos sem registrar credenciais. O arquivo
   exportado contém dados sensíveis; registrar tamanho e SHA-256, transmitir
   criptografado e verificar o hash no destino.
4. Copiar integralmente `UPLOAD_DIR` mantendo nomes, subdiretórios e bytes; não
   renomear pelo nome original. Transferir para diretório novo, sem links
   simbólicos e sem sobrescrever dados existentes, por canal criptografado.
   Preservar permissões compatíveis com o usuário do serviço e restringir
   leitura. Conferir se referências antigas têm separadores Windows, colisões
   de caixa, arquivos ausentes ou nomes incompatíveis.

   Por exemplo, depois de conferir que a árvore não contém links ou arquivos
   especiais, criar um arquivo protegido na origem com
   `tar -C <uploads-origem> -cf <arquivo-upload.tar> .`, registrar seu tamanho e
   SHA-256, transmitir por canal criptografado e verificar o mesmo SHA-256 no
   destino. Inspecionar entradas antes de extrair e recusar caminhos absolutos,
   `..` e links. Em diretório novo e vazio, extrair com
   `tar -C <uploads-destino-vazio> -xf <arquivo-upload.tar>`; aplicar dono e
   permissões mínimas deliberadamente, sem confiar em permissões de origem.
   Comparar as árvores como no passo 6 antes de apagar qualquer cópia.
5. Restaurar **somente em banco novo e vazio** explicitamente identificado,
   com papel de destino previamente preparado; não usar `--clean`:

   ```text
   pg_restore --exit-on-error --no-owner --no-acl --dbname=<banco-destino-vazio> <arquivo-protegido>
   psql -X -q -A -t --dbname=<banco-destino> --file=scripts/transfer-db-snapshot.sql --output=<snapshot-destino>
   ```

   Comparar snapshots integralmente, sem enviar resultados ao chat. Verificar
   objetos/constraints, sequências, tamanho total e histórico completo
   `_prisma_migrations`, inclusive checksums e estados; comparar com os arquivos
   de migração do release antes de iniciar a aplicação. Como `--no-owner` e
   `--no-acl` não preservam privilégios, recriar e validar concessões e roles
   separadamente. Dump lógico não inclui roles globais.
6. Exportar de **cada banco autorizado** o inventário de documentos com
   `psql -X -q -A -t --output=<arquivo-protegido> -c
   "SELECT row_to_json(d) FROM (SELECT file_path, file_name, file_size FROM
   public.property_documents ORDER BY id) d"`; conferir origem e destino e
   manter esse JSONL protegido. Compare os diretórios com:

   ```text
   node scripts/verify-upload-copy.cjs <uploads-origem> <uploads-destino> <documentos-destino.jsonl>
   ```

   Executar onde ambos os diretórios estiverem acessíveis com segurança. O
   verificador compara todos os caminhos, contagens, tamanhos e SHA-256,
   rejeita links e identifica referências ausentes, inválidas ou com tamanho
   divergente; registros sem caminho são contados para análise. O snapshot do
   banco também compara `file_name` e todos os demais campos. Investigar
   arquivos sem referência e discrepâncias antes do corte.
7. Em ambiente restrito, testar login, leitura e download, constraints e
   operações autorizadas em cópia isolada; avaliar dados de teste descartáveis.
   Não usar gravações de teste no banco final sem autorização. Testar retorno
   ao NestJS e obter aprovação antes de alterar DNS, firewall ou iniciar serviços.

## Rollback Linux no VPS

Preparar previamente artefato Linux versionado do NestJS, dependências e
Prisma Client compatíveis, configuração segura e serviço/container privado
independente do Go. Ambos devem usar o mesmo contrato de `/api`, esquema,
segredo JWT e upload persistente, sem iniciar simultaneamente workers que
gravem dados. Não usar os launchers `.cmd`/PowerShell do Windows no VPS.

Durante o congelamento, conferir backup restaurável, testar NestJS em rede
privada e preparar troca reversível do upstream do proxy. Na decisão de
rollback, interromper gravações e worker Go, validar schema e arquivos,
redirecionar o proxy para NestJS, verificar login/leitura/download e liberar
gravações somente após aprovação. Se uma migração incompatível tiver ocorrido,
restaurar banco **e** arquivos do mesmo ponto consistente e informar perda
potencial das gravações posteriores; não restaurar cegamente um backup antigo.
Se já houver gravações no destino, não voltar para a origem local sem plano
autorizado de reconciliação. Manter backups e artefatos de ambas as versões.
