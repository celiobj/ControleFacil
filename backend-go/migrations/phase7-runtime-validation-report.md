# Validação runtime da Fase 7

## Escopo e ambiente

Comparação das cinco rotas autenticadas de documentos entre NestJS e Go:

- `GET /properties/:propertyId/documents`
- `POST /properties/:propertyId/documents`
- `GET /documents/:id/download`
- `PATCH /documents/:id`
- `DELETE /documents/:id`

As APIs apontaram exclusivamente para um PostgreSQL 16 descartável em
`tmpfs` e compartilharam um diretório de upload temporário. Os testes Go também
usaram `t.TempDir()`. Nenhum banco PRD/HML foi acessado; o frontend não foi
alterado nem direcionado ao Go.

## Comparação de contratos

- As duas APIs aceitaram JWT, retornaram `401` sem autenticação e listaram os
  mesmos documentos e metadados do banco compartilhado.
- Uploads feitos por cada backend foram listados pelo outro. Foram comparados
  nome original sanitizado, MIME arbitrário (`application/x-phase7`), tamanho,
  enums, data, título e descrição (`notes` no banco).
- Atualizações de `type`, `title`, `status`, `documentDate` e `description`,
  incluindo `description: null`, produziram o mesmo estado serializado.
- Download retornou bytes idênticos e os mesmos cabeçalhos
  `Content-Type`/`Content-Disposition`.
- Remoção por qualquer backend retornou `{ "deleted": true }`; as listagens
  subsequentes coincidiram.
- Enum inválido retornou `400` e a mesma mensagem de validação nos dois
  backends.
- Nome multipart com separadores de caminho e caracteres inseguros foi salvo
  como `report_phase7_.PDF`, sem usar o nome do cliente como caminho de disco.

## Limite, caminhos e falhas

| Cenário | NestJS | Go |
|---|---:|---:|
| Upload de `25 MiB - 1 byte` | `201` | `201` |
| Upload de exatamente `25 MiB` | `413` | `413` |
| Upload acima de `25 MiB` | `413` | `413` |
| Caminho persistido `../../../outside.txt` no download | `400` | `400` |
| Falha do PostgreSQL ao criar a linha após gravar arquivo | `500`; arquivo removido, nenhuma linha | `500`; arquivo removido, nenhuma linha |
| Falha do PostgreSQL ao excluir a linha após remover arquivo | `500`; linha mantida, arquivo ausente | `500`; linha mantida, arquivo ausente |

O limite reproduz a semântica observada do Multer: o valor configurado de
25 MiB é um limiar exclusivo, portanto o tamanho exato também recebe `413`.
Nas falhas de exclusão, o download posterior retorna `404` nas duas APIs. Esse
estado inconsistente é comportamento existente do NestJS e foi mantido, não
mascarado.

Testes Go adicionais, usando somente diretórios temporários, confirmam que
operações de leitura e gravação não atravessam um symlink para fora de
`UPLOAD_DIR`; também verificam que uma falha de remoção do arquivo impede a
tentativa de excluir a linha do banco. O NestJS já tinha testes unitários de
nome/caminho e travessia lexical; a comparação HTTP também confirmou a
rejeição de caminho escapando da raiz.

## Verificações

- `go test ./... -count=1`: passou, incluindo integração PostgreSQL, CRUD de
  documentos e triggers descartáveis para testar falhas reais de insert/delete.
- `go vet ./...`: passou.
- `go build ./...`: passou.
- `npm test -- --runInBand src/documents/documents.service.spec.ts`: 1 suíte,
  2 testes passaram.
- `npm run build` no NestJS: passou.
- A execução de binários Go de teste no Windows continua bloqueada pela
  política de Controle de Aplicativo; a suíte foi executada no container Linux
  `golang:1.24`.

## Pendência conhecida

Se a exclusão no banco falhar depois que o arquivo foi removido, permanece uma
linha sem arquivo, tal como no NestJS. Alterar essa ordem ou introduzir
reconciliação exigiria uma decisão de contrato/consistência separada.

Fase 7 concluída. A Fase 8 não foi iniciada; aguarda decisão do usuário.
