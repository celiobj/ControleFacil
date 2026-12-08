# Validação runtime da Fase 6

## Escopo

Comparação autenticada das rotas implementadas no Go com a API NestJS:

- `GET /dashboard`
- `GET /reports/profit`
- `GET /reports/expenses`
- `GET /reports/profit.csv`

O frontend permaneceu inalterado e apontando para a API atual. Nenhuma
conexão a banco PRD/HML foi feita; as APIs usaram somente a base descartável.

## Ambiente e dados

As duas APIs usaram o mesmo PostgreSQL 16 descartável, em armazenamento
`tmpfs`, com o schema aplicado pelo runner. Os dados equivalentes foram
criados pelas rotas NestJS e lidos por ambas as APIs com o mesmo JWT. O
conjunto incluiu um imóvel vendido com aquisição, despesas e reformas; dois
imóveis não vendidos, um com avaliação nas notas e outro com fallback para a
avaliação do leilão; e um imóvel cancelado para verificar sua exclusão.

O container, os registros de teste e os processos das APIs foram encerrados
após a comparação. Credenciais temporárias não foram registradas.

## Verificações e resultados

| Resultado | NestJS e Go |
|---|---:|
| Total investido | `341500` |
| Total vendido | `150000` |
| Lucro acumulado | `28500` |
| Lucro projetado | `175000` |
| ROI médio vendido | `25.56053811659193` |
| Imóveis incluídos | `3`; o imóvel cancelado foi excluído |

- Os campos agregados, status, operações, valores financeiros e `saleDate`
  coincidiram em `/dashboard`; `/reports/profit` retornou o mesmo resumo.
- `/reports/expenses` retornou os mesmos dois grupos, com valores Decimal
  serializados como strings e contagens iguais: `ITBI/PENDENTE` (`21000`, 2)
  e `IPTU/EFETIVADA` (`10500`, 2).
- `/reports/profit.csv` coincidiu no cabeçalho, conteúdo de cada linha,
  `Content-Type` e `Content-Disposition`.
- As linhas CSV foram comparadas sem considerar a ordem: o NestJS não declara
  ordenação para o conjunto de imóveis, portanto a ordem observada pode variar.
- As quatro rotas usam autenticação JWT; o teste de handler confirmou `401` em
  cada uma sem credenciais.

Também passaram `go test ./... -count=1` com a integração PostgreSQL,
`go vet ./...`, `go build ./...`, `npm run build` no NestJS e os dois testes
direcionados do serviço de dashboard.

## Pendência

A ordem das linhas CSV não faz parte de uma ordenação explícita do contrato
NestJS. Se for necessário garantir uma ordem determinística para consumidores
do CSV, isso deve ser definido como requisito antes de uma alteração contratual.
O botão de exportação da tela React continua sem handler de download conforme o
contrato inventariado; a interface foi mantida intacta por solicitação do
usuário. Não há pendência técnica conhecida no backend da Fase 6. A Fase 7 não
foi iniciada e aguarda decisão do usuário.
