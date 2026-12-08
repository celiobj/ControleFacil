# Controle Fácil API contract inventory

This inventory was prepared from the NestJS controllers, services, DTOs,
`backend/prisma/schema.prisma`, and the frontend API calls. It is the behavior
baseline for the phased Go migration. The existing NestJS backend remains the
production implementation until every route has parity and comparison tests
pass.

## Runtime and common behavior

- Frontend calls the API at the current hostname on port `3000` (PRD) or
  `3001` (HML). It stores a separate bearer token per environment and sends
  `Authorization: Bearer <accessToken>`.
- Nest enables CORS and a global `ValidationPipe({ whitelist: true, transform:
  true })`. Controllers using `any` request bodies do not get DTO validation.
- `JwtGuard` protects every route below except `POST /auth/login` and
  `POST /auth/register`. It checks a bearer token; there is no role-specific
  authorization guard. JWTs are signed using `JWT_SECRET` and expire after
  eight hours.
- Nest's default HTTP statuses apply: `POST` returns `201`; `GET`, `PATCH`,
  and `DELETE` return `200` unless a route specifies otherwise. Errors are
  Nest exception responses (for example `statusCode`, `message`, `error`).
- Prisma uses PostgreSQL UUID strings and the existing schema/migration history.
  Do not rename columns, recreate tables, or seed over existing rows.

## Route inventory

| Method and path | Auth | Request/query | Response and observed behavior |
|---|---|---|---|
| `POST /auth/login` | Public | `{ email, password }` | `{ accessToken, user: { id, name, email, role } }`; email is trimmed/lowercased; inactive/missing user or wrong password returns 401. |
| `POST /auth/register` | Public | `{ name, email, password }` | User `{ id, name, email, role, active }`; name is trimmed, email lowercased, default role `INVESTIDOR`; duplicate email returns 409. |
| `GET /users` | Bearer | — | Users ordered by name; fields `id,name,email,role,active,createdAt,updatedAt`. |
| `PATCH /users/:id` | Bearer | Optional `name,role,active,password` | Updated user `{ id,name,email,role,active }`; an included password is bcrypt-hashed. |
| `PATCH /users/:id/password` | Bearer | `{ password }` | Same update response; endpoint extracts the body property directly and does not apply the update DTO's eight-character minimum. |
| `DELETE /users/:id` | Bearer | — | Soft-deactivates the user and returns `{ id,name,email,role,active:false }`. |
| `GET /properties` | Bearer | `city,neighborhood,status,type,page,limit` | `{ data: Property[], meta: { page,limit,total,pages } }`; case-insensitive contains filters; `page` min 1, `limit` clamped 1–100 (default 20); newest `updatedAt` first; each row includes `auction` and `sale`. |
| `POST /properties/import/caixa/text` | Bearer | `{ text }` | Caixa listing parser fields: `title,type,negotiationType,negotiationDeadline,address,number,complement,neighborhood,city,state,zipCode,totalArea,builtArea,registryNumber,description,status,notes`; rejects empty, >30,000 chars, or unrecognized title/address. |
| `GET /properties/:id` | Bearer | — | Property with `auction,expenses,renovations,sale,statusHistory`; status history is ordered oldest first. |
| `POST /properties` | Bearer | `PropertyDto` (below) | Created property with generated `CF-####` code; transaction also records initial status history, then creates/ensures its default checklist. Supplied `code` is ignored. |
| `PATCH /properties/:id` | Bearer | Partial `PropertyDto` | Updated property. A status change atomically writes status history and a `STATUS_CHANGE` event with actor ID. |
| `DELETE /properties/:id` | Bearer | — | Does not delete the row; changes status to `CANCELADO` through the property update path. |
| `GET /acquisitions?propertyId=` | Bearer | Optional property UUID | Acquisitions newest-created first, each including property and its auction. |
| `GET /acquisitions/:id` | Bearer | — | One acquisition with property and auction; missing record returns 404. |
| `POST /acquisitions` | Bearer | `CreateAcquisitionDto` | Creates acquisition with included property/auction; duplicate per property is 409; missing property is 404. |
| `PATCH /acquisitions/:id` | Bearer | Partial `CreateAcquisitionDto` | Updates only supplied fields; duplicate property is 409; missing acquisition/property is 404. |
| `GET /expenses?propertyId=` | Bearer | Optional property UUID | Expenses newest-date first; includes property `{ code,title }`. |
| `POST /expenses` | Bearer | Expense fields described below | Creates expense; defaults status to `PENDENTE`; contractor partner, if supplied, must be `EMPREITEIRA` and supplies the contractor name when omitted. |
| `PATCH /expenses/:id/status` | Bearer | `{ status: ExpenseStatus }` | Updated expense status. |
| `DELETE /expenses/:id` | Bearer | — | Deletes and returns the deleted expense row. |
| `GET /renovations?propertyId=` | Bearer | Optional property UUID | Renovations newest `startDate` first. |
| `POST /renovations` | Bearer | Renovation fields described below | Creates renovation; supplier partner, if supplied, must be `EMPREITEIRA` and supplies supplier name when omitted. |
| `GET /auctions` | Bearer | — | Auctions newest-date first, each including property. |
| `POST /auctions` | Bearer | Auction fields described below | Upserts by `propertyId`; marks property `ARREMATADO`; records status history when changed and always records `ARREMATACAO` event at auction date. |
| `GET /sales` | Bearer | — | Sales newest-date first, each including property. |
| `POST /sales` | Bearer | Sale fields described below | Upserts by `propertyId`; marks property `VENDIDO`; records status history when changed and always records `VENDA` event at sale date. |
| `GET /partners?type=&search=` | Bearer | Optional type and case-insensitive search | Partner rows newest-created first; search covers name, company, document, email. |
| `POST /partners` | Bearer | Partner DTO (below) | Created partner. |
| `PATCH /partners/:id` | Bearer | Partial Partner DTO | Updated partner; empty optional document/email/phone/company/notes values become `null`; missing ID is 404. |
| `DELETE /partners/:id` | Bearer | — | Deletes and returns partner; missing ID is 404. |
| `GET /dashboard` | Bearer | — | Dashboard summary described under calculations. |
| `GET /properties/:propertyId/financial` | Bearer | — | Financial summary with ten numeric fields described under calculations; missing property is 404. |
| `GET /reports/profit` | Bearer | — | Same response as `GET /dashboard`. |
| `GET /reports/expenses` | Bearer | — | Prisma group-by rows by `category,status`, with `_sum.amount` and `_count.id`. |
| `GET /reports/profit.csv` | Bearer | — | UTF-8 CSV attachment `relatorio-lucro.csv`, semicolon-delimited, header `codigo;imovel;custo_total;venda;lucro_liquido;roi`; one row per dashboard operation. |
| `GET /properties/:propertyId/documents` | Bearer | — | Documents newest `uploadedAt` first. |
| `POST /properties/:propertyId/documents` | Bearer | Multipart: required `file,type,title`; optional `documentDate,status,description` | Stores file under `UPLOAD_DIR/properties/:propertyId/documents` using generated UUID name; original filename is metadata; enforces the NestJS/Multer 25 MiB threshold; description maps to database `notes`. |
| `GET /documents/:id/download` | Bearer | — | Binary file with recorded MIME type and download filename; missing record/file returns 404. |
| `PATCH /documents/:id` | Bearer | Partial document DTO | Updates `type,title,status,documentDate,description` (`description` maps to `notes`). |
| `DELETE /documents/:id` | Bearer | — | Deletes stored file and document row; response `{ deleted: true }`. |
| `GET /properties/:propertyId/events` | Bearer | — | Events ordered `occurredAt desc, createdAt desc`; includes author `{ id,name }`. |
| `POST /properties/:propertyId/events` | Bearer | `CreateEventDto` | Creates event with authenticated user ID; missing event date uses database default; response includes author. |
| `GET /properties/:propertyId/checklist` | Bearer | — | Ensures checklist exists, inserts any missing default items without deleting custom/completed ones; returns checklist and `progress:{total,completed,percentage}`. |
| `POST /properties/:propertyId/checklist/items` | Bearer | Required `phase,stage,task`; optional `responsible,responsibleUserId,dueDate,notes` | Adds item at next sort order; category mirrors stage and title mirrors task; assigned user must be active. |
| `PATCH /checklist/items/:itemId` | Bearer | Optional `status,responsible,responsibleUserId,dueDate,notes` | Updates item; status `CONCLUIDO` sets `completedAt`, another supplied status clears it; assigned user must be active. |
| `GET /properties/:propertyId/regularization` | Bearer | — | Existing regularization with tasks ordered by `sortOrder` and responsible-user projection, or `null`. |
| `POST /properties/:propertyId/regularization` | Bearer | Optional `status,startedAt,completedAt,notes` | Upserts regularization and adds missing default tasks; preserves existing/custom tasks; returns regularization with tasks. |
| `PATCH /regularization/:id` | Bearer | Partial regularization DTO | Updated regularization and tasks. |
| `GET /properties/:propertyId/regularization/tasks` | Bearer | — | Task list; returns `[]` if no regularization exists. |
| `POST /properties/:propertyId/regularization/tasks` | Bearer | Task DTO (below) | Ensures regularization/default tasks, then appends custom task at next sort order; assigned user must be active. |
| `PATCH /regularization/tasks/:id` | Bearer | Partial task DTO plus optional status | Updates task; `COMPLETED` sets `completedAt`, other supplied statuses clear it; assigned user must be active. |
| `GET /properties/:propertyId/possession` | Bearer | — | Possession row or `null`; adds `alert` only when `occupationStatus === OCCUPIED`. |
| `POST /properties/:propertyId/possession` | Bearer | Possession DTO (below) | Upserts one possession per property and returns the same occupation alert field. |
| `PATCH /possession/:id` | Bearer | Partial Possession DTO | Updates possession and returns occupation alert field. |
| `GET /properties/:propertyId/scenarios` | Bearer | — | Scenarios ordered oldest-created first. |
| `POST /properties/:propertyId/scenarios` | Bearer | Scenario DTO (below) | Computes and persists projected brokerage, net profit, and ROI; `SELECTED` demotes prior selected scenarios for the property to `ACTIVE` transactionally. |
| `PATCH /scenarios/:id` | Bearer | Partial Scenario DTO | Recalculates results from current property costs; selecting demotes other selected scenarios transactionally. |
| `DELETE /scenarios/:id` | Bearer | — | Deletes and returns scenario row; missing ID is 404. |

## Verified frontend/NestJS route discrepancy

The route inventory above reflects the current NestJS controller: its
`OperationsController` uses `@Controller()` and exposes `POST /renovations`;
the NestJS bootstrap does not set a global prefix. However,
`frontend/src/PropertyOperationTab.tsx` submits renovations to
`POST /operations/renovations`, and the frontend API client uses the host/port
base URL without rewriting that path. The current frontend path therefore does
not match the NestJS route.

The user explicitly authorized a Go compatibility route for this case. Go
exposes both `POST /renovations` and `POST /operations/renovations` through the
same authenticated handler and repository behavior. NestJS and the frontend
remain unchanged.

## DTOs and request fields

- **PropertyDto**: `title,type,address,neighborhood,city,state` required;
  optional `code` (max 30; ignored on create), `negotiationType`,
  `negotiationDeadline` (date), `number,complement,zipCode,totalArea,builtArea,
  registryNumber,description,status,notes`. Types/status/negotiation values
  must be schema enums. Area inputs accept numbers or decimal strings with
  comma converted to dot.
- Property codes use the maximum numeric sequence found among the 200 most
  recently created properties, then probe for an unused `CF-####` code.
- **CreateAcquisitionDto**: required UUID `propertyId`; optional nonnegative
  2-decimal `purchasePrice,auctioneerCommission,ownResourcesAmount,fgtsAmount,
  financingAmount,otherResourcesAmount`; optional dates
  `purchaseDate,acquisitionDate,paymentDate`; optional enums
  `paymentMethod,status,source`; optional nullable `notes` (max 2,000).
- **PartnerDto**: required `type,name` (name max 120); optional
  `document` (18), `email`, `phone` (30), `company` (120), `notes`.
  Empty optional text maps to null during create/update transforms.
- **Expense**: frontend sends `propertyId,category,status,financialCategory,
  renovationId,description,amount,date,receiptPath,contractor,
  contractorPartnerId,notes`. The controller accepts `any`; service validates
  supplied contractor partner type. `status` defaults to `PENDENTE`.
- **Renovation**: frontend sends `propertyId,description,supplier,
  supplierPartnerId,plannedAmount,contractedAmount,actualAmount,startDate,
  endDate,status`; status defaults from PostgreSQL/Prisma to `PLANEJADA`.
- **Auction**: frontend sends `propertyId,auctioneer,auctioneerPartnerId,broker,
  brokerPartnerId,portal,processNumber,auctionValue,auctionDate,notes`;
  optional `appraisalValue,minimumValue,acquisitionDate` are persisted too.
  Supplied partner IDs must be `LEILOEIRO` and `CORRETOR`, respectively.
- **Sale**: frontend sends `propertyId,buyer,buyerPartnerId,saleAmount,saleDate,
  brokerage,taxes,notes`; buyer partner must be `COMPRADOR`.
- **Document DTO**: required enum `type`, required `title` (max 200); optional
  enum `status`, date `documentDate`, nullable `description` (max 2,000).
  Upload accepts arbitrary file formats and preserves the submitted MIME type;
  neither the NestJS endpoint nor the frontend defines a MIME/extension
  allow-list. The current Multer threshold returns `413` for a file whose size
  is exactly 25 MiB as well as larger files, so the largest accepted upload is
  one byte below that threshold. On upload, a failed database create triggers
  best-effort removal of the just-written file. Delete removes the file before
  deleting its database row; if row deletion fails, the row remains without its
  file. The Go implementation preserves these observed storage/database
  ordering semantics and constrains file operations to the configured upload
  root.
- **CreateEventDto**: required enum `type`, required `title` (max 200);
  optional nullable `description` (max 2,000) and date `eventDate`.
- **Regularization DTO**: status enum and nullable `startedAt,completedAt,notes`
  are optional. **Regularization task DTO**: optional category enum, required
  `title` (max 200), optional `description,responsible,responsibleUserId,
  dueDate,cost,notes`; cost must be nonnegative with at most 2 decimals.
  Task status enum is accepted on update.
- **Possession DTO**: optional `status,occupationStatus,possessionDate,
  keyReceivedDate,inspectionDate,notes`; the schema also contains `occupant`,
  but the DTO does not expose it.
- **Scenario DTO**: required `name` (max 120) and nonnegative 2-decimal
  `salePrice`; optional nonnegative `brokeragePercent` (up to 4 decimals),
  `brokerageAmount` (2 decimals), `taxes,otherSaleCosts` (2 decimals),
  `status,notes`. Frontend sends `salePrice,brokeragePercent,taxes,
  otherSaleCosts`.
- **Checklist create/update DTOs** are stated in their route rows. Status is
  the enum `ChecklistItemStatus`.

## Persisted enum contracts

Values below are the exact union of the current Prisma schema enums; retain
legacy aliases, even where the frontend displays both forms.

| Enum | Values |
|---|---|
| `Role` | `ADMIN`, `INVESTIDOR`, `CONSULTA` |
| `PropertyStatus` | `EM_ANALISE`, `ARREMATADO`, `REGULARIZACAO`, `REFORMA`, `PRONTO_PARA_VENDA`, `VENDIDO`, `CANCELADO` |
| `PropertyType` | `CASA`, `APARTAMENTO`, `TERRENO`, `COMERCIAL`, `RURAL`, `OUTRO` |
| `PropertyNegotiationType` | `LEILAO_SFI`, `EXERCICIO_DIREITO_PREFERENCIA`, `LICITACAO_ABERTA`, `VENDA_ONLINE`, `COMPRA_DIRETA` |
| `ExpenseCategory` | `ITBI`, `CARTORIO`, `ADVOGADO`, `CONDOMINIO`, `IPTU`, `REFORMA`, `LIMPEZA`, `ENERGIA`, `AGUA`, `FINANCIAMENTO`, `TAXAS`, `OUTROS` |
| `ExpenseStatus` | `PENDENTE`, `EFETIVADA` |
| `FinancialCostCategory` | `ACQUISITION`, `REGULARIZATION`, `POSSESSION`, `RENOVATION`, `OPERATIONAL`, `FINANCING`, `SALE`, `OTHER` |
| `RenovationStatus` | `PLANEJADA`, `EM_ANDAMENTO`, `CONCLUIDA` |
| `ChecklistItemStatus` | `PENDENTE`, `EM_ANDAMENTO`, `CONCLUIDO`, `NAO_APLICAVEL` |
| `PartnerType` | `LEILOEIRO`, `CORRETOR`, `EMPREITEIRA`, `COMPRADOR` |
| `AcquisitionStatus` | `PLANNED`, `COMPLETED`, `CANCELLED` |
| `AcquisitionPaymentMethod` | `OWN_RESOURCES`, `FGTS`, `FINANCING`, `FGTS_AND_OWN_RESOURCES`, `FINANCING_AND_OWN_RESOURCES`, `FGTS_AND_FINANCING`, `MIXED`, `OTHER` |
| `AcquisitionSource` | `AUCTION`, `DIRECT`, `PREFERENCE`, `ONLINE`, `OTHER` |
| `PropertyDocumentType` | `REGISTRY`, `AUCTION_NOTICE`, `PURCHASE_CONTRACT`, `TAX`, `CERTIFICATE`, `PHOTO`, `OTHER`, `EDITAL`, `ANUNCIO_CAIXA`, `MATRICULA`, `CERTIDAO_MATRICULA`, `TERMO_ARREMATACAO`, `COMPROVANTE_PAGAMENTO`, `COMPROVANTE_FGTS`, `CONTRATO_CAIXA`, `ITBI`, `COMPROVANTE_ITBI`, `PROTOCOLO_CARTORIO`, `REGISTRO_IMOVEL`, `MATRICULA_ATUALIZADA`, `IPTU`, `CONDOMINIO`, `VISTORIA`, `ORCAMENTO`, `NOTA_FISCAL`, `FOTO`, `CONTRATO_VENDA`, `OUTRO` |
| `PropertyDocumentStatus` | `PENDING`, `VALID`, `EXPIRED`, `REJECTED`, `RECEIVED`, `VALIDATED`, `CANCELLED`, `PENDENTE`, `RECEBIDO`, `VALIDADO`, `VENCIDO`, `CANCELADO` |
| `RegularizationStatus` | `NOT_STARTED`, `IN_PROGRESS`, `COMPLETED`, `BLOCKED`, `PENDENTE`, `EM_ANDAMENTO`, `CONCLUIDA`, `BLOQUEADA` |
| `RegularizationTaskCategory` | `CAIXA`, `CARTORIO`, `PREFEITURA`, `ITBI`, `CONDOMINIO`, `DOCUMENTACAO`, `JURIDICO`, `OUTROS` |
| `RegularizationTaskStatus` | `PENDING`, `IN_PROGRESS`, `COMPLETED`, `BLOCKED`, `CANCELLED` |
| `PossessionStatus` | `NOT_TAKEN`, `PENDING`, `TAKEN`, `DISPUTED`, `VACANT` |
| `OccupationStatus` | `UNKNOWN`, `VACANT`, `OCCUPIED`, `FORMER_OWNER`, `TENANT`, `THIRD_PARTY`, `DISPUTED` |
| `PropertyEventType` | `NOTE`, `STATUS_CHANGE`, `DOCUMENT`, `POSSESSION`, `REGULARIZATION`, `EXPENSE`, `SALE`, `OTHER`, `ANALISE`, `LANCE`, `ARREMATACAO`, `PAGAMENTO`, `FGTS`, `FINANCIAMENTO`, `ITBI`, `CARTORIO`, `REFORMA`, `DOCUMENTO`, `REGULARIZACAO`, `POSSE`, `DESPESA`, `VENDA`, `OUTRO` |
| `SaleScenarioStatus` | `DRAFT`, `ACTIVE`, `SELECTED`, `ARCHIVED` |

## Calculations and lifecycle rules

- Financial `purchaseCost` uses `acquisition.purchasePrice` when non-null,
  otherwise `auction.auctionValue`. `expenses` sums every expense amount
  regardless of status, including `PENDENTE`; `renovations` sums
  `actualAmount` regardless of renovation status; `pendingExpenses` sums
  `plannedAmount` only for renovations in `PLANEJADA`. Thus a planned
  renovation with a nonzero actual amount contributes to both fields.
  `costTotal` is purchase + expenses + realized renovations;
  `plannedCostTotal` adds pending renovation amounts.
  `saleCosts` is brokerage + taxes; `netProfit = sale - costTotal - saleCosts`;
  `roi = netProfit / costTotal * 100` without rounding, or zero when cost is
  zero.
- Dashboard excludes `CANCELADO` properties. It returns `totalInvested`,
  `totalSold`, `accumulatedProfit`, `projectedProfit`, `averageRoi`,
  `propertyCount`, `byStatus`, and operation rows
  `{ propertyId,code,title,costTotal,sale,netProfit,roi,projectedProfit,saleDate }`.
  Projection is 90% of appraisal/market value minus auction purchase plus
  expense-ratio simulation investment; appraisal from notes takes precedence
  over auction appraisal.
- Scenario brokerage is an explicit `brokerageAmount`, otherwise sale price
  times `brokeragePercent / 100`, rounded to two decimals, otherwise zero.
  Scenario net profit subtracts realized property `costTotal`, brokerage,
  taxes, and other sale costs. ROI uses `costTotal` as capital and is rounded
  to four decimals, or zero when `costTotal` is zero. Creating or updating a
  scenario with status `SELECTED` transactionally changes other selected
  scenarios for that property to `ACTIVE`.
- A background process checks expired negotiation deadlines every minute.
  Properties still `EM_ANALISE` whose deadline is before today's local
  midnight become `CANCELADO` in a transaction with status history and a
  `STATUS_CHANGE` event.
- Default checklist and regularization tasks are append-only reconciliation:
  missing defaults are added but user-created/current rows are not removed.
  A checklist's progress excludes `NAO_APLICAVEL` from the denominator.
- Frontend uses `/dashboard` for its Reports screen; the reports endpoints
  remain part of the backend contract even where no current frontend call was
  found. `/reports/profit.csv` is implemented by the backend but the current
  Reports button has no download handler.

## Source anchors

- Nest routes and services: [backend/src](../../backend/src)
- DTO enums and PostgreSQL model: [schema.prisma](../../backend/prisma/schema.prisma)
- Frontend API/environment setup: [api.ts](../../frontend/src/api.ts)
- Frontend route consumers, forms, and document handling:
  [PropertyOperationTab.tsx](../../frontend/src/PropertyOperationTab.tsx),
  [App.tsx](../../frontend/src/App.tsx),
  [ChecklistPage.tsx](../../frontend/src/ChecklistPage.tsx),
  [ExpensesPage.tsx](../../frontend/src/ExpensesPage.tsx),
  [PurchaseTransaction.tsx](../../frontend/src/PurchaseTransaction.tsx),
  [SaleTransaction.tsx](../../frontend/src/SaleTransaction.tsx),
  [PartnersPage.tsx](../../frontend/src/PartnersPage.tsx).
