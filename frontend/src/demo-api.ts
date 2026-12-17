import {
  AxiosError,
  AxiosHeaders,
  type AxiosAdapter,
  type AxiosResponse,
  type InternalAxiosRequestConfig,
} from "axios";

type DemoRecord = Record<string, any> & { id: string };
type DemoState = {
  properties: DemoRecord[];
  partners: DemoRecord[];
  expenses: DemoRecord[];
  renovations: DemoRecord[];
  auctions: DemoRecord[];
  sales: DemoRecord[];
  acquisitions: DemoRecord[];
  regularizations: DemoRecord[];
  possessions: DemoRecord[];
  documents: DemoRecord[];
  events: DemoRecord[];
  scenarios: DemoRecord[];
  checklistItems: DemoRecord[];
  users: DemoRecord[];
};

const STORAGE_KEY = "controle_facil_demo_data_v1";
const TODAY = new Date().toISOString().slice(0, 10);
const uuid = (number: number) =>
  `00000000-0000-4000-8000-${String(number).padStart(12, "0")}`;
let nextId = 100;
const newId = () =>
  globalThis.crypto?.randomUUID?.() ??
  `demo-${Date.now().toString(36)}-${(nextId++).toString(36)}`;
const now = () => new Date().toISOString();
const money = (value: unknown) => Number(value ?? 0) || 0;
const errorMessage = (error: unknown) =>
  error instanceof Error ? error.message : String(error);

function seedDemoData(): DemoState {
  const propertyOne = uuid(1);
  const propertyTwo = uuid(2);
  const propertyThree = uuid(3);
  const propertyFour = uuid(4);
  const auctioneer = uuid(10);
  const broker = uuid(11);
  const contractor = uuid(12);
  const buyer = uuid(13);
  const createdAt = "2026-01-15T12:00:00.000Z";
  const properties = [
    {
      id: propertyOne,
      code: "CF-0001",
      title: "Apartamento Vila Mariana",
      type: "APARTAMENTO",
      negotiationType: "LEILAO_SFI",
      negotiationDeadline: null,
      address: "Rua Domingos de Morais",
      number: "1200",
      complement: "Apto 42",
      neighborhood: "Vila Mariana",
      city: "São Paulo",
      state: "SP",
      zipCode: "04010-100",
      totalArea: 74,
      builtArea: 68,
      registryNumber: "123.456",
      description: "Apartamento fictício usado na demonstração.",
      status: "REFORMA",
      notes: "Valor de avaliação: R$ 420.000,00",
      createdAt,
      updatedAt: createdAt,
    },
    {
      id: propertyTwo,
      code: "CF-0002",
      title: "Casa Jardim América",
      type: "CASA",
      negotiationType: "VENDA_ONLINE",
      negotiationDeadline: null,
      address: "Rua das Acácias",
      number: "85",
      complement: "",
      neighborhood: "Jardim América",
      city: "Campinas",
      state: "SP",
      zipCode: "13050-120",
      totalArea: 160,
      builtArea: 112,
      registryNumber: "987.654",
      description: "Imóvel de exemplo com venda registrada.",
      status: "VENDIDO",
      notes: "Imóvel de demonstração.",
      createdAt: "2026-02-01T12:00:00.000Z",
      updatedAt: createdAt,
    },
    {
      id: propertyThree,
      code: "CF-0003",
      title: "Terreno Parque das Flores",
      type: "TERRENO",
      negotiationType: "COMPRA_DIRETA",
      negotiationDeadline: null,
      address: "Avenida Ipês",
      number: "s/n",
      complement: "",
      neighborhood: "Parque das Flores",
      city: "Curitiba",
      state: "PR",
      zipCode: "81500-000",
      totalArea: 300,
      builtArea: null,
      registryNumber: "456.789",
      description: "Terreno fictício sem operações financeiras.",
      status: "EM_ANALISE",
      notes: "Dados inteiramente fictícios.",
      createdAt: "2026-02-10T12:00:00.000Z",
      updatedAt: createdAt,
    },
    {
      id: propertyFour,
      code: "CF-0004",
      title: "Apartamento Centro Histórico",
      type: "APARTAMENTO",
      negotiationType: "LEILAO_SFI",
      negotiationDeadline: null,
      address: "Rua do Comércio",
      number: "310",
      complement: "Apto 12",
      neighborhood: "Centro",
      city: "Porto Alegre",
      state: "RS",
      zipCode: "90010-120",
      totalArea: 58,
      builtArea: 54,
      registryNumber: "654.321",
      description: "Ativo disponível para registrar uma compra.",
      status: "EM_ANALISE",
      notes: "Valor de avaliação: R$ 280.000,00",
      createdAt: "2026-02-12T12:00:00.000Z",
      updatedAt: createdAt,
    },
  ];
  const partners = [
    { id: auctioneer, type: "LEILOEIRO", name: "Marina Leilões", company: "Marina Leilões", document: "00.000.000/0001-00", email: "contato@exemplo.invalid", phone: "(11) 3000-0001", notes: "Contato fictício.", createdAt },
    { id: broker, type: "CORRETOR", name: "Rafael Corretor", company: "Imóveis Modelo", email: "rafael@exemplo.invalid", phone: "(11) 3000-0002", createdAt },
    { id: contractor, type: "EMPREITEIRA", name: "Reforma Modelo", company: "Reforma Modelo Ltda.", email: "obras@exemplo.invalid", phone: "(11) 3000-0003", createdAt },
    { id: buyer, type: "COMPRADOR", name: "Camila Compradora", company: "Compradora Exemplo", email: "camila@exemplo.invalid", phone: "(11) 3000-0004", createdAt },
  ];
  const renovations = [
    { id: uuid(30), propertyId: propertyOne, description: "Pintura e acabamento", supplier: "Reforma Modelo", supplierPartnerId: contractor, plannedAmount: 12000, contractedAmount: 10500, actualAmount: 4000, status: "EM_ANDAMENTO", startDate: "2026-02-03T12:00:00.000Z", endDate: null },
  ];
  const auctions = [
    { id: uuid(40), propertyId: propertyOne, auctioneerPartnerId: auctioneer, brokerPartnerId: broker, auctioneer: "Marina Leilões", broker: "Rafael Corretor", portal: "Portal de demonstração", processNumber: "DEMO-2026-001", appraisalValue: 420000, minimumValue: 210000, auctionValue: 245000, auctionDate: "2026-01-20T12:00:00.000Z", acquisitionDate: "2026-01-20T12:00:00.000Z", notes: "Registro fictício." },
    { id: uuid(42), propertyId: propertyTwo, auctioneerPartnerId: auctioneer, auctioneer: "Marina Leilões", broker: null, portal: "Portal de demonstração", processNumber: "DEMO-2026-002", appraisalValue: 380000, minimumValue: 190000, auctionValue: 280000, auctionDate: "2026-02-01T12:00:00.000Z", acquisitionDate: "2026-02-01T12:00:00.000Z", notes: "Registro fictício da aquisição do imóvel vendido." },
  ];
  const sales = [
    { id: uuid(41), propertyId: propertyTwo, buyerPartnerId: buyer, buyer: "Camila Compradora", saleAmount: 350000, saleDate: "2026-02-15T12:00:00.000Z", brokerage: 10500, taxes: 3500, notes: "Venda de exemplo." },
  ];
  const expenses = [
    { id: uuid(50), propertyId: propertyOne, category: "ITBI", financialCategory: "ACQUISITION", description: "ITBI de demonstração", amount: 4900, date: "2026-01-22T12:00:00.000Z", status: "EFETIVADA", notes: "Despesa fictícia.", property: { code: "CF-0001", title: "Apartamento Vila Mariana" } },
    { id: uuid(51), propertyId: propertyOne, category: "REFORMA", financialCategory: "RENOVATION", renovationId: renovations[0].id, contractor: "Reforma Modelo", contractorPartnerId: contractor, description: "Materiais para pintura", amount: 4000, date: "2026-02-05T12:00:00.000Z", status: "PENDENTE", notes: "Despesa fictícia.", property: { code: "CF-0001", title: "Apartamento Vila Mariana" } },
    { id: uuid(52), propertyId: propertyTwo, category: "CARTORIO", financialCategory: "REGULARIZATION", description: "Registro do imóvel", amount: 2300, date: "2026-02-04T12:00:00.000Z", status: "EFETIVADA", notes: "", property: { code: "CF-0002", title: "Casa Jardim América" } },
  ];
  const users = [
    { id: uuid(20), name: "Alex Administrador", email: "admin@demo.invalid", role: "ADMIN", active: true, createdAt, updatedAt: createdAt },
    { id: uuid(21), name: "Patrícia Operações", email: "operacoes@demo.invalid", role: "INVESTIDOR", active: true, createdAt, updatedAt: createdAt },
  ];
  const checklistItems = [
    { id: uuid(60), propertyId: propertyOne, phase: "ANTES DO LANCE", stage: "Análise", task: "Conferir matrícula do imóvel", responsible: "Equipe de demonstração", responsibleUserId: null, dueDate: "2026-03-01T12:00:00.000Z", status: "CONCLUIDO", notes: "" },
    { id: uuid(61), propertyId: propertyOne, phase: "ARREMATAÇÃO", stage: "Pagamento", task: "Confirmar pagamento do lance", responsible: "Equipe de demonstração", responsibleUserId: users[0].id, dueDate: "2026-03-08T12:00:00.000Z", status: "EM_ANDAMENTO", notes: "" },
    { id: uuid(62), propertyId: propertyOne, phase: "REFORMA", stage: "Execução", task: "Acompanhar serviços contratados", responsible: "Reforma Modelo", responsibleUserId: null, dueDate: "2026-03-20T12:00:00.000Z", status: "PENDENTE", notes: "" },
    { id: uuid(63), propertyId: propertyTwo, phase: "VENDA", stage: "Documentação", task: "Arquivar contrato de venda", responsible: "Equipe de demonstração", responsibleUserId: null, dueDate: null, status: "CONCLUIDO", notes: "" },
    { id: uuid(64), propertyId: propertyThree, phase: "ANTES DO LANCE", stage: "Análise", task: "Analisar documentação", responsible: "", responsibleUserId: null, dueDate: null, status: "PENDENTE", notes: "" },
    { id: uuid(65), propertyId: propertyFour, phase: "ANTES DO LANCE", stage: "Análise", task: "Verificar condições do leilão", responsible: "", responsibleUserId: null, dueDate: null, status: "PENDENTE", notes: "" },
  ];
  const events = [
    { id: uuid(70), propertyId: propertyOne, type: "ANALISE", title: "Imóvel incluído no portfólio", description: "Registro inicial fictício.", occurredAt: "2026-01-15T12:00:00.000Z", user: { id: users[0].id, name: users[0].name } },
    { id: uuid(71), propertyId: propertyOne, type: "ARREMATACAO", title: "Arrematação registrada", description: "", occurredAt: "2026-01-20T12:00:00.000Z", user: { id: users[0].id, name: users[0].name } },
    { id: uuid(72), propertyId: propertyOne, type: "REFORMA", title: "Reforma iniciada", description: "Serviços de pintura e acabamento.", occurredAt: "2026-02-03T12:00:00.000Z", user: { id: users[1].id, name: users[1].name } },
  ];
  return {
    properties,
    partners,
    expenses,
    renovations,
    auctions,
    sales,
    acquisitions: [],
    regularizations: [],
    possessions: [],
    documents: [],
    events,
    scenarios: [
      { id: uuid(80), propertyId: propertyOne, name: "Base", status: "ACTIVE", projectedSalePrice: 390000, projectedBrokerage: 11700, projectedTaxes: 3900, otherSaleCosts: 0, netProfit: 120000, roi: 47.15, createdAt },
    ],
    checklistItems,
    users,
  };
}

function readState(): DemoState {
  if (typeof sessionStorage === "undefined") {
    throw new Error("A demonstração local requer um navegador com sessionStorage.");
  }
  const saved = sessionStorage.getItem(STORAGE_KEY);
  if (saved) {
    try {
      return JSON.parse(saved) as DemoState;
    } catch (error) {
      throw new Error(`Não foi possível ler os dados desta sessão: ${errorMessage(error)}`);
    }
  }
  const seeded = seedDemoData();
  writeState(seeded);
  return seeded;
}

function writeState(state: DemoState) {
  try {
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify(state));
  } catch (error) {
    throw new Error(`Não foi possível salvar os dados desta sessão: ${errorMessage(error)}`);
  }
}

export function clearDemoData(): void {
  if (typeof sessionStorage !== "undefined") {
    sessionStorage.removeItem(STORAGE_KEY);
  }
}

const propertyOf = (state: DemoState, id: string) =>
  state.properties.find((property) => property.id === id);
const partnerOf = (state: DemoState, id?: string | null) =>
  id ? state.partners.find((partner) => partner.id === id) : undefined;
const userOf = (state: DemoState, id?: string | null) =>
  id ? state.users.find((user) => user.id === id) : undefined;
const ensureProperty = (state: DemoState, id: string) => {
  const property = propertyOf(state, id);
  if (!property) throw apiError(404, "Imóvel não encontrado.");
  return property;
};
const ensurePartner = (state: DemoState, id: string | undefined, type: string) => {
  if (!id) return undefined;
  const partner = partnerOf(state, id);
  if (!partner || partner.type !== type) {
    throw apiError(400, "Parceiro inválido para esta operação.");
  }
  return partner;
};
const sortedByDate = (items: DemoRecord[], field: string) =>
  [...items].sort((a, b) => String(b[field] ?? "").localeCompare(String(a[field] ?? "")));
const propertyLabelData = (property?: DemoRecord) =>
  property ? { code: property.code, title: property.title } : undefined;

function addStatusHistory(state: DemoState, property: DemoRecord, status: string) {
  if (property.status === status) return;
  const previous = property.status;
  property.status = status;
  property.updatedAt = now();
  property.statusHistory ??= [];
  property.statusHistory.push({
    id: newId(),
    propertyId: property.id,
    fromStatus: previous,
    toStatus: status,
    changedAt: now(),
  });
}

function enrichedProperty(state: DemoState, property: DemoRecord) {
  const auction = state.auctions.find((item) => item.propertyId === property.id) ?? null;
  const sale = state.sales.find((item) => item.propertyId === property.id) ?? null;
  return {
    ...property,
    auction: auction ? { ...auction } : null,
    sale: sale ? { ...sale } : null,
    expenses: state.expenses.filter((item) => item.propertyId === property.id).map((item) => ({
      ...item,
      property: propertyLabelData(property),
    })),
    renovations: state.renovations.filter((item) => item.propertyId === property.id).map((item) => ({
      ...item,
      supplierPartner: partnerOf(state, item.supplierPartnerId) ?? null,
    })),
    statusHistory: [...(property.statusHistory ?? [])],
  };
}

function financialSummary(state: DemoState, propertyId: string) {
  const property = ensureProperty(state, propertyId);
  const acquisition = state.acquisitions.find((item) => item.propertyId === propertyId);
  const auction = state.auctions.find((item) => item.propertyId === propertyId);
  const sale = state.sales.find((item) => item.propertyId === propertyId);
  const expenses = state.expenses.filter((item) => item.propertyId === propertyId);
  const renovations = state.renovations.filter((item) => item.propertyId === propertyId);
  const purchaseCost = money(acquisition?.purchasePrice ?? auction?.auctionValue);
  const expenseTotal = expenses.reduce((sum, item) => sum + money(item.amount), 0);
  const renovationTotal = renovations.reduce((sum, item) => sum + money(item.actualAmount), 0);
  const pendingExpenses = renovations
    .filter((item) => item.status === "PLANEJADA")
    .reduce((sum, item) => sum + money(item.plannedAmount), 0);
  const costTotal = purchaseCost + expenseTotal + renovationTotal;
  const plannedCostTotal = costTotal + pendingExpenses;
  const saleAmount = money(sale?.saleAmount);
  const saleCosts = money(sale?.brokerage) + money(sale?.taxes);
  const netProfit = saleAmount - costTotal - saleCosts;
  return {
    purchaseCost,
    expenses: expenseTotal,
    renovations: renovationTotal,
    pendingExpenses,
    costTotal,
    plannedCostTotal,
    sale: saleAmount,
    saleCosts,
    netProfit,
    roi: costTotal > 0 ? (netProfit / costTotal) * 100 : 0,
    property,
  };
}

function dashboardSummary(state: DemoState) {
  const properties = state.properties.filter((property) => property.status !== "CANCELADO");
  const rows = properties.map((property) => {
    const finances = financialSummary(state, property.id);
    const purchase = money(state.auctions.find((item) => item.propertyId === property.id)?.auctionValue);
    const launchedExpenses = state.expenses
      .filter((item) => item.propertyId === property.id)
      .reduce((sum, item) => sum + money(item.amount), 0);
    const marketFromNotes = property.notes?.match(/Valor de avalia[çc][ãa]o:\s*R\$\s*([\d.]+(?:,\d+)?)/i)?.[1];
    const appraisal = marketFromNotes
      ? Number(marketFromNotes.replace(/\./g, "").replace(",", "."))
      : money(state.auctions.find((item) => item.propertyId === property.id)?.appraisalValue);
    const projectedProfit = finances.sale
      ? 0
      : appraisal * 0.9 - purchase - launchedExpenses;
    return {
      propertyId: property.id,
      code: property.code,
      title: property.title,
      costTotal: finances.costTotal,
      sale: finances.sale,
      netProfit: finances.netProfit,
      roi: finances.roi,
      projectedProfit,
      saleDate: state.sales.find((item) => item.propertyId === property.id)?.saleDate,
    };
  });
  const sold = rows.filter((item) => item.sale > 0);
  const byStatus: Record<string, number> = {};
  for (const property of properties) byStatus[property.status] = (byStatus[property.status] ?? 0) + 1;
  return {
    totalInvested: rows.reduce((sum, item) => sum + item.costTotal, 0),
    totalSold: sold.reduce((sum, item) => sum + item.sale, 0),
    accumulatedProfit: sold.reduce((sum, item) => sum + item.netProfit, 0),
    projectedProfit: rows.reduce((sum, item) => sum + item.projectedProfit, 0),
    averageRoi: sold.length ? sold.reduce((sum, item) => sum + item.roi, 0) / sold.length : 0,
    propertyCount: properties.length,
    byStatus,
    operations: rows,
  };
}

function checklistForProperty(state: DemoState, propertyId: string) {
  ensureProperty(state, propertyId);
  const items: DemoRecord[] = state.checklistItems
    .filter((item) => item.propertyId === propertyId)
    .map((item) => ({
      ...item,
      responsibleUser: userOf(state, item.responsibleUserId) ?? null,
    }));
  const completed = items.filter((item) => item.status === "CONCLUIDO").length;
  return {
    items,
    progress: {
      completed,
      total: items.length,
      percentage: items.length ? Math.round((completed / items.length) * 100) : 0,
    },
  };
}

function apiError(status: number, message: string) {
  const statusText = ({ 400: "Bad Request", 401: "Unauthorized", 403: "Forbidden", 404: "Not Found", 409: "Conflict" } as Record<number, string>)[status] ?? "Demo API Error";
  return { status, statusText, data: { statusCode: status, message, error: statusText } };
}

function parseBody(config: InternalAxiosRequestConfig): any {
  const value = config.data;
  if (value == null || value === "") return {};
  if (typeof FormData !== "undefined" && value instanceof FormData) return value;
  if (typeof value === "string") {
    try {
      return JSON.parse(value);
    } catch {
      return value;
    }
  }
  return value;
}

function requestUrl(config: InternalAxiosRequestConfig) {
  const url = new URL(config.url ?? "/", "http://controle-facil-demo.local");
  const params = config.params as Record<string, unknown> | undefined;
  if (params && typeof params === "object") {
    for (const [key, value] of Object.entries(params)) {
      if (value === undefined || value === null) continue;
      url.searchParams.delete(key);
      (Array.isArray(value) ? value : [value]).forEach((item) =>
        url.searchParams.append(key, String(item)),
      );
    }
  }
  return { path: url.pathname.replace(/\/+$/, "") || "/", query: url.searchParams };
}

function propertyImport(text: unknown) {
  if (typeof text !== "string" || !text.trim()) throw apiError(400, "Cole o texto do anúncio da CAIXA.");
  if (text.length > 30_000) throw apiError(400, "O texto colado excede o limite permitido.");
  const lines = text.replace(/\r\n?/g, "\n").split("\n").map((line) => line.trim()).filter(Boolean);
  const value = (label: string) =>
    lines.find((line) => line.toLocaleLowerCase("pt-BR").startsWith(`${label.toLocaleLowerCase("pt-BR")}:`))
      ?.slice(label.length + 1).trim() ?? "";
  const typeText = value("Tipo de imóvel").toLocaleLowerCase("pt-BR");
  const type = typeText.includes("apartamento") ? "APARTAMENTO"
    : typeText.includes("casa") ? "CASA"
      : typeText.includes("terreno") ? "TERRENO"
        : typeText.includes("rural") ? "RURAL"
          : typeText.includes("comercial") ? "COMERCIAL" : "OUTRO";
  const address = value("Endereço");
  if (!lines[0] || !address) {
    throw apiError(400, "Não foi possível identificar o título e o endereço. Cole o texto completo do anúncio.");
  }
  return {
    title: lines[0],
    type,
    negotiationType: "",
    negotiationDeadline: "",
    address,
    number: "",
    complement: "",
    neighborhood: value("Bairro"),
    city: value("Cidade"),
    state: value("Estado"),
    zipCode: value("CEP"),
    totalArea: "",
    builtArea: "",
    registryNumber: "",
    description: value("Descrição"),
    status: "EM_ANALISE",
    notes: "Importado localmente para demonstração.",
  };
}

function userView(user: DemoRecord) {
  const { password: _password, ...view } = user;
  return view;
}

async function dispatch(state: DemoState, config: InternalAxiosRequestConfig): Promise<unknown> {
  const method = (config.method ?? "get").toLowerCase();
  const { path, query } = requestUrl(config);
  const body = parseBody(config);
  const match = (pattern: RegExp) => path.match(pattern);
  if (path === "/auth/login" && method === "post") {
    if (!body.email || !body.password) throw apiError(400, "Informe e-mail e senha.");
    const user = state.users.find((item) => item.email.toLowerCase() === String(body.email).toLowerCase());
    if (!user || user.active === false) throw apiError(401, "Acesso de demonstração inválido.");
    return { accessToken: `demo-session-${user.id}`, user: userView(user) };
  }
  if (path === "/auth/register" && method === "post") {
    if (state.users.some((item) => item.email.toLowerCase() === String(body.email ?? "").toLowerCase())) {
      throw apiError(409, "Este e-mail já está cadastrado.");
    }
    if (!body.name || !body.email || String(body.password ?? "").length < 8) {
      throw apiError(400, "Informe nome, e-mail e uma senha com ao menos 8 caracteres.");
    }
    const user = { id: newId(), name: body.name, email: body.email, role: "INVESTIDOR", active: true, createdAt: now(), updatedAt: now() };
    state.users.push(user);
    return userView(user);
  }
  if (path === "/dashboard" && method === "get") return dashboardSummary(state);
  if (path === "/properties/import/caixa/text" && method === "post") return propertyImport(body.text);
  if (path === "/properties" && method === "get") {
    const page = Math.max(1, Number(query.get("page") ?? 1));
    const limit = Math.min(100, Math.max(1, Number(query.get("limit") ?? 20)));
    let rows = state.properties.filter((property) =>
      (!query.get("city") || property.city.toLocaleLowerCase().includes(query.get("city")!.toLocaleLowerCase())) &&
      (!query.get("neighborhood") || property.neighborhood.toLocaleLowerCase().includes(query.get("neighborhood")!.toLocaleLowerCase())) &&
      (!query.get("status") || property.status === query.get("status")) &&
      (!query.get("type") || property.type === query.get("type")),
    );
    rows = sortedByDate(rows, "updatedAt");
    const total = rows.length;
    return { data: rows.slice((page - 1) * limit, page * limit).map((item) => enrichedProperty(state, item)), meta: { page, limit, total, pages: Math.ceil(total / limit) } };
  }
  if (path === "/properties" && method === "post") {
    if (!body.title || !body.city || !body.neighborhood || !body.address) throw apiError(400, "Informe título, endereço, bairro e cidade.");
    const id = newId();
    const nextCode = `CF-${String(Math.max(0, ...state.properties.map((item) => Number(item.code?.match(/\d+/)?.[0] ?? 0))) + 1).padStart(4, "0")}`;
    const property = { ...body, id, code: body.code ?? nextCode, status: body.status ?? "EM_ANALISE", createdAt: now(), updatedAt: now(), statusHistory: [{ id: newId(), propertyId: id, fromStatus: null, toStatus: body.status ?? "EM_ANALISE", changedAt: now() }] };
    state.properties.push(property);
    state.checklistItems.push({ id: newId(), propertyId: id, phase: "ANTES DO LANCE", stage: "Análise", task: "Conferir documentação do imóvel", status: "PENDENTE", responsible: "", responsibleUserId: null, dueDate: null, notes: "" });
    return enrichedProperty(state, property);
  }
  const propertyMatch = match(/^\/properties\/([^/]+)$/);
  if (propertyMatch && method === "get") return enrichedProperty(state, ensureProperty(state, propertyMatch[1]));
  if (propertyMatch && method === "patch") {
    const property = ensureProperty(state, propertyMatch[1]);
    if (body.status && body.status !== property.status) {
      addStatusHistory(state, property, body.status);
    }
    Object.assign(property, body, { updatedAt: now() });
    return enrichedProperty(state, property);
  }
  if (propertyMatch && method === "delete") {
    const property = ensureProperty(state, propertyMatch[1]);
    state.properties = state.properties.filter((item) => item.id !== property.id);
    for (const key of ["expenses", "renovations", "auctions", "sales", "acquisitions", "regularizations", "possessions", "documents", "events", "scenarios", "checklistItems"] as const) {
      state[key] = state[key].filter((item) => item.propertyId !== property.id);
    }
    return { id: property.id };
  }
  if (path === "/partners" && method === "get") {
    return sortedByDate(state.partners, "createdAt").filter((item) => !query.get("type") || item.type === query.get("type"));
  }
  if (path === "/partners" && method === "post") {
    if (!body.name || !body.type) throw apiError(400, "Informe o nome e tipo do parceiro.");
    const partner = { ...body, id: newId(), createdAt: now() };
    state.partners.push(partner);
    return partner;
  }
  const partnerMatch = match(/^\/partners\/([^/]+)$/);
  if (partnerMatch && method === "patch") {
    const partner = state.partners.find((item) => item.id === partnerMatch[1]);
    if (!partner) throw apiError(404, "Parceiro não encontrado.");
    Object.assign(partner, body);
    return partner;
  }
  if (partnerMatch && method === "delete") {
    if (!state.partners.some((item) => item.id === partnerMatch[1])) throw apiError(404, "Parceiro não encontrado.");
    state.partners = state.partners.filter((item) => item.id !== partnerMatch[1]);
    return { id: partnerMatch[1] };
  }
  if (path === "/users/assignees" && method === "get") {
    return state.users.map((user) => ({ id: user.id, name: user.name, active: user.active }));
  }
  if (path === "/users" && method === "get") return state.users.map(userView);
  if (path === "/users" && method === "post") {
    if (!body.name || !body.email || String(body.password ?? "").length < 8) throw apiError(400, "Informe nome, e-mail e uma senha com ao menos 8 caracteres.");
    if (state.users.some((user) => user.email.toLowerCase() === String(body.email).toLowerCase())) throw apiError(409, "Este e-mail já está cadastrado.");
    const user = { id: newId(), name: body.name, email: body.email, role: body.role ?? "INVESTIDOR", active: true, createdAt: now(), updatedAt: now() };
    state.users.push(user);
    return userView(user);
  }
  const userPasswordMatch = match(/^\/users\/([^/]+)\/password$/);
  if (userPasswordMatch && method === "patch") {
    const user = state.users.find((item) => item.id === userPasswordMatch[1]);
    if (!user) throw apiError(404, "Usuário não encontrado.");
    if (String(body.password ?? "").length < 8) throw apiError(400, "A senha deve ter ao menos 8 caracteres.");
    return userView(user);
  }
  const userMatch = match(/^\/users\/([^/]+)$/);
  if (userMatch && method === "patch") {
    const user = state.users.find((item) => item.id === userMatch[1]);
    if (!user) throw apiError(404, "Usuário não encontrado.");
    Object.assign(user, body, { updatedAt: now() });
    return userView(user);
  }
  if (userMatch && method === "delete") {
    const user = state.users.find((item) => item.id === userMatch[1]);
    if (!user) throw apiError(404, "Usuário não encontrado.");
    user.active = false;
    return userView(user);
  }
  if (path === "/expenses" && method === "get") {
    return sortedByDate(state.expenses.filter((item) => !query.get("propertyId") || item.propertyId === query.get("propertyId")), "date")
      .map((item) => ({ ...item, property: propertyLabelData(propertyOf(state, item.propertyId)) }));
  }
  if (path === "/expenses" && method === "post") {
    ensureProperty(state, String(body.propertyId ?? ""));
    if (!body.description || !body.category || !Number.isFinite(Number(body.amount)) || Number(body.amount) < 0 || !body.date) throw apiError(400, "Dados da despesa inválidos.");
    const contractor = ensurePartner(state, body.contractorPartnerId, "EMPREITEIRA");
    const expense = { ...body, id: newId(), amount: Number(body.amount), status: body.status ?? "PENDENTE", contractor: body.contractor ?? contractor?.name, date: new Date(body.date).toISOString(), property: propertyLabelData(propertyOf(state, body.propertyId)) };
    state.expenses.push(expense);
    return expense;
  }
  const expenseStatusMatch = match(/^\/expenses\/([^/]+)\/status$/);
  if (expenseStatusMatch && method === "patch") {
    const expense = state.expenses.find((item) => item.id === expenseStatusMatch[1]);
    if (!expense) throw apiError(404, "Despesa não encontrada.");
    if (!["PENDENTE", "EFETIVADA"].includes(body.status)) throw apiError(400, "Situação da despesa inválida.");
    expense.status = body.status;
    return expense;
  }
  const expenseMatch = match(/^\/expenses\/([^/]+)$/);
  if (expenseMatch && method === "delete") {
    if (!state.expenses.some((item) => item.id === expenseMatch[1])) throw apiError(404, "Despesa não encontrada.");
    state.expenses = state.expenses.filter((item) => item.id !== expenseMatch[1]);
    return { id: expenseMatch[1] };
  }
  if (path === "/renovations" && method === "get") {
    return sortedByDate(state.renovations.filter((item) => !query.get("propertyId") || item.propertyId === query.get("propertyId")), "startDate");
  }
  if ((path === "/renovations" || path === "/operations/renovations") && method === "post") {
    ensureProperty(state, String(body.propertyId ?? ""));
    const supplier = ensurePartner(state, body.supplierPartnerId, "EMPREITEIRA");
    if (!body.description) throw apiError(400, "Informe a descrição da reforma.");
    const renovation = { ...body, id: newId(), supplier: body.supplier ?? supplier?.name, plannedAmount: money(body.plannedAmount), contractedAmount: money(body.contractedAmount), actualAmount: money(body.actualAmount), status: body.status ?? "PLANEJADA" };
    state.renovations.push(renovation);
    return renovation;
  }
  if (path === "/auctions" && method === "get") return sortedByDate(state.auctions, "auctionDate").map((item) => ({ ...item, property: propertyOf(state, item.propertyId) }));
  if (path === "/auctions" && method === "post") {
    const property = ensureProperty(state, String(body.propertyId ?? ""));
    const seller = ensurePartner(state, body.auctioneerPartnerId, "LEILOEIRO");
    const selectedBroker = ensurePartner(state, body.brokerPartnerId, "CORRETOR");
    if (!body.auctionDate || !Number.isFinite(Number(body.auctionValue))) throw apiError(400, "Dados da arrematação inválidos.");
    let auction = state.auctions.find((item) => item.propertyId === property.id);
    if (!auction) {
      auction = { id: newId(), propertyId: property.id };
      state.auctions.push(auction);
    }
    Object.assign(auction, body, { auctioneer: body.auctioneer ?? seller?.name ?? "Leiloeiro de demonstração", broker: body.broker ?? selectedBroker?.name, auctionValue: Number(body.auctionValue), appraisalValue: money(body.appraisalValue), minimumValue: money(body.minimumValue), auctionDate: new Date(body.auctionDate).toISOString() });
    addStatusHistory(state, property, "ARREMATADO");
    state.events.push({ id: newId(), propertyId: property.id, type: "ARREMATACAO", title: "Arrematação registrada", description: "", occurredAt: auction.auctionDate, user: userView(state.users[0]) });
    return auction;
  }
  if (path === "/sales" && method === "get") return sortedByDate(state.sales, "saleDate").map((item) => ({ ...item, property: propertyOf(state, item.propertyId) }));
  if (path === "/sales" && method === "post") {
    const property = ensureProperty(state, String(body.propertyId ?? ""));
    const selectedBuyer = ensurePartner(state, body.buyerPartnerId, "COMPRADOR");
    if (!body.saleDate || !Number.isFinite(Number(body.saleAmount))) throw apiError(400, "Dados da venda inválidos.");
    let sale = state.sales.find((item) => item.propertyId === property.id);
    if (!sale) {
      sale = { id: newId(), propertyId: property.id };
      state.sales.push(sale);
    }
    Object.assign(sale, body, { buyer: body.buyer ?? selectedBuyer?.name ?? "Comprador de demonstração", saleAmount: Number(body.saleAmount), brokerage: money(body.brokerage), taxes: money(body.taxes), saleDate: new Date(body.saleDate).toISOString() });
    addStatusHistory(state, property, "VENDIDO");
    state.events.push({ id: newId(), propertyId: property.id, type: "VENDA", title: "Venda registrada", description: "", occurredAt: sale.saleDate, user: userView(state.users[0]) });
    return sale;
  }
  if (path === "/acquisitions" && method === "get") {
    return state.acquisitions.filter((item) => !query.get("propertyId") || item.propertyId === query.get("propertyId"));
  }
  const acquisitionMatch = match(/^\/acquisitions\/([^/]+)$/);
  if (acquisitionMatch && method === "get") {
    const acquisition = state.acquisitions.find((item) => item.id === acquisitionMatch[1]);
    if (!acquisition) throw apiError(404, "Aquisição não encontrada.");
    return acquisition;
  }
  if (path === "/acquisitions" && method === "post") {
    ensureProperty(state, String(body.propertyId ?? ""));
    const existing = state.acquisitions.find((item) => item.propertyId === body.propertyId);
    const acquisition = { ...(existing ?? {}), ...body, id: existing?.id ?? newId(), updatedAt: now() };
    if (existing) Object.assign(existing, acquisition);
    else state.acquisitions.push(acquisition);
    return acquisition;
  }
  if (acquisitionMatch && method === "patch") {
    const acquisition = state.acquisitions.find((item) => item.id === acquisitionMatch[1]);
    if (!acquisition) throw apiError(404, "Aquisição não encontrada.");
    Object.assign(acquisition, body, { updatedAt: now() });
    return acquisition;
  }
  const checklistMatch = match(/^\/properties\/([^/]+)\/checklist$/);
  if (checklistMatch && method === "get") return checklistForProperty(state, checklistMatch[1]);
  const checklistAddMatch = match(/^\/properties\/([^/]+)\/checklist\/items$/);
  if (checklistAddMatch && method === "post") {
    ensureProperty(state, checklistAddMatch[1]);
    if (!body.phase || !body.stage || !body.task) throw apiError(400, "Informe fase, etapa e tarefa.");
    const item = { ...body, id: newId(), propertyId: checklistAddMatch[1], status: "PENDENTE", responsibleUserId: body.responsibleUserId || null };
    state.checklistItems.push(item);
    return item;
  }
  const checklistItemMatch = match(/^\/checklist\/items\/([^/]+)$/);
  if (checklistItemMatch && method === "patch") {
    const item = state.checklistItems.find((record) => record.id === checklistItemMatch[1]);
    if (!item) throw apiError(404, "Item do checklist não encontrado.");
    Object.assign(item, body);
    item.responsibleUserId = body.responsibleUserId === "" ? null : body.responsibleUserId ?? item.responsibleUserId;
    item.responsibleUser = userOf(state, item.responsibleUserId) ?? null;
    return item;
  }
  const regularizationPath = match(/^\/properties\/([^/]+)\/regularization$/);
  if (regularizationPath && method === "get") {
    ensureProperty(state, regularizationPath[1]);
    return state.regularizations.find((item) => item.propertyId === regularizationPath[1]) ?? null;
  }
  if (regularizationPath && method === "post") {
    ensureProperty(state, regularizationPath[1]);
    let record = state.regularizations.find((item) => item.propertyId === regularizationPath[1]);
    if (!record) {
      record = { id: newId(), propertyId: regularizationPath[1], status: "PENDENTE", startedAt: null, completedAt: null, notes: "", tasks: [] };
      state.regularizations.push(record);
    }
    Object.assign(record, body);
    return record;
  }
  const regularizationTaskList = match(/^\/properties\/([^/]+)\/regularization\/tasks$/);
  if (regularizationTaskList && method === "get") {
    ensureProperty(state, regularizationTaskList[1]);
    return state.regularizations.find((item) => item.propertyId === regularizationTaskList[1])?.tasks ?? [];
  }
  if (regularizationTaskList && method === "post") {
    const propertyId = regularizationTaskList[1];
    ensureProperty(state, propertyId);
    let regularization = state.regularizations.find((item) => item.propertyId === propertyId);
    if (!regularization) {
      regularization = { id: newId(), propertyId, status: "PENDENTE", startedAt: null, completedAt: null, notes: "", tasks: [] };
      state.regularizations.push(regularization);
    }
    if (body.responsibleUserId && !userOf(state, body.responsibleUserId)) throw apiError(404, "Usuário ativo não encontrado.");
    const task = { ...body, id: newId(), regularizationId: regularization.id, status: "PENDING", cost: money(body.cost), responsibleUser: userOf(state, body.responsibleUserId) ?? null };
    regularization.tasks.push(task);
    return task;
  }
  const regularizationMatch = match(/^\/regularization\/([^/]+)$/);
  if (regularizationMatch && method === "patch") {
    const record = state.regularizations.find((item) => item.id === regularizationMatch[1]);
    if (!record) throw apiError(404, "Regularização não encontrada.");
    Object.assign(record, body);
    return record;
  }
  const regularizationTaskMatch = match(/^\/regularization\/tasks\/([^/]+)$/);
  if (regularizationTaskMatch && method === "patch") {
    for (const record of state.regularizations) {
      const task = record.tasks.find((item: DemoRecord) => item.id === regularizationTaskMatch[1]);
      if (task) {
        Object.assign(task, body);
        task.responsibleUserId = body.responsibleUserId === "" ? null : body.responsibleUserId ?? task.responsibleUserId;
        task.responsibleUser = userOf(state, task.responsibleUserId) ?? null;
        return task;
      }
    }
    throw apiError(404, "Tarefa de regularização não encontrada.");
  }
  const possessionPath = match(/^\/properties\/([^/]+)\/possession$/);
  if (possessionPath && method === "get") {
    ensureProperty(state, possessionPath[1]);
    return state.possessions.find((item) => item.propertyId === possessionPath[1]) ?? null;
  }
  if (possessionPath && method === "post") {
    const propertyId = possessionPath[1];
    ensureProperty(state, propertyId);
    let possession = state.possessions.find((item) => item.propertyId === propertyId);
    if (!possession) {
      possession = { id: newId(), propertyId };
      state.possessions.push(possession);
    }
    Object.assign(possession, body);
    possession.alert = possession.occupationStatus === "OCCUPIED" ? "Imóvel ocupado. Avaliar procedimento com advogado especializado." : null;
    return possession;
  }
  const possessionMatch = match(/^\/possession\/([^/]+)$/);
  if (possessionMatch && method === "patch") {
    const possession = state.possessions.find((item) => item.id === possessionMatch[1]);
    if (!possession) throw apiError(404, "Registro de posse não encontrado.");
    Object.assign(possession, body);
    possession.alert = possession.occupationStatus === "OCCUPIED" ? "Imóvel ocupado. Avaliar procedimento com advogado especializado." : null;
    return possession;
  }
  const documentsPath = match(/^\/properties\/([^/]+)\/documents$/);
  if (documentsPath && method === "get") {
    ensureProperty(state, documentsPath[1]);
    return sortedByDate(state.documents.filter((item) => item.propertyId === documentsPath[1]), "createdAt");
  }
  if (documentsPath && method === "post") {
    ensureProperty(state, documentsPath[1]);
    const form = body as any;
    const isFormData = typeof FormData !== "undefined" && form instanceof FormData;
    const file = isFormData ? form.get("file") as File | null : null;
    const title = isFormData ? String(form.get("title") ?? "") : String(form.title ?? "");
    const type = isFormData ? String(form.get("type") ?? "OUTRO") : String(form.type ?? "OUTRO");
    if (!title || !file) throw apiError(400, "Informe o nome e o arquivo do documento.");
    if (file.size >= 25 * 1024 * 1024) throw apiError(400, "O arquivo deve ter menos de 25 MiB.");
    const bytes = new Uint8Array(await file.arrayBuffer());
    let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 0x8000) {
      binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
    }
    const document = {
      id: newId(),
      propertyId: documentsPath[1],
      type,
      title,
      documentDate: isFormData ? String(form.get("documentDate") || TODAY) : String(form.documentDate || TODAY),
      description: isFormData ? String(form.get("description") || "") : String(form.description || ""),
      status: isFormData ? String(form.get("status") || "RECEBIDO") : String(form.status || "RECEBIDO"),
      fileName: file.name,
      fileSize: file.size,
      mimeType: file.type || "application/octet-stream",
      contents: btoa(binary),
      createdAt: now(),
    };
    state.documents.push(document);
    return document;
  }
  const documentDownload = match(/^\/documents\/([^/]+)\/download$/);
  if (documentDownload && method === "get") {
    const file = state.documents.find((item) => item.id === documentDownload[1]);
    if (!file) throw apiError(404, "Documento não encontrado.");
    if (typeof file.contents !== "string") throw apiError(404, "Conteúdo do documento indisponível.");
    const binary = atob(file.contents);
    const bytes = Uint8Array.from(binary, (character) => character.charCodeAt(0));
    return new Blob([bytes], { type: file.mimeType });
  }
  const documentMatch = match(/^\/documents\/([^/]+)$/);
  if (documentMatch && method === "patch") {
    const document = state.documents.find((item) => item.id === documentMatch[1]);
    if (!document) throw apiError(404, "Documento não encontrado.");
    Object.assign(document, body);
    return document;
  }
  if (documentMatch && method === "delete") {
    if (!state.documents.some((item) => item.id === documentMatch[1])) throw apiError(404, "Documento não encontrado.");
    state.documents = state.documents.filter((item) => item.id !== documentMatch[1]);
    return { id: documentMatch[1] };
  }
  const financialPath = match(/^\/properties\/([^/]+)\/financial$/);
  if (financialPath && method === "get") {
    const { property: _property, ...summary } = financialSummary(state, financialPath[1]);
    return summary;
  }
  const scenariosPath = match(/^\/properties\/([^/]+)\/scenarios$/);
  if (scenariosPath && method === "get") return state.scenarios.filter((item) => item.propertyId === scenariosPath[1]);
  if (scenariosPath && method === "post") {
    const propertyId = scenariosPath[1];
    ensureProperty(state, propertyId);
    const salePrice = Number(body.salePrice);
    if (!body.name || !Number.isFinite(salePrice)) throw apiError(400, "Informe nome e preço de venda do cenário.");
    const finances = financialSummary(state, propertyId);
    const projectedBrokerage = salePrice * money(body.brokeragePercent) / 100;
    const projectedTaxes = money(body.taxes);
    const netProfit = salePrice - projectedBrokerage - projectedTaxes - money(body.otherSaleCosts) - finances.costTotal;
    const scenario = { ...body, id: newId(), propertyId, status: "DRAFT", projectedSalePrice: salePrice, projectedBrokerage, projectedTaxes, netProfit, roi: finances.costTotal ? (netProfit / finances.costTotal) * 100 : 0, createdAt: now() };
    state.scenarios.push(scenario);
    return scenario;
  }
  const scenarioMatch = match(/^\/scenarios\/([^/]+)$/);
  if (scenarioMatch && method === "patch") {
    const scenario = state.scenarios.find((item) => item.id === scenarioMatch[1]);
    if (!scenario) throw apiError(404, "Cenário não encontrado.");
    Object.assign(scenario, body);
    return scenario;
  }
  if (scenarioMatch && method === "delete") {
    if (!state.scenarios.some((item) => item.id === scenarioMatch[1])) throw apiError(404, "Cenário não encontrado.");
    state.scenarios = state.scenarios.filter((item) => item.id !== scenarioMatch[1]);
    return { id: scenarioMatch[1] };
  }
  const eventsPath = match(/^\/properties\/([^/]+)\/events$/);
  if (eventsPath && method === "get") return sortedByDate(state.events.filter((item) => item.propertyId === eventsPath[1]), "occurredAt");
  if (eventsPath && method === "post") {
    ensureProperty(state, eventsPath[1]);
    if (!body.title) throw apiError(400, "Informe o título do evento.");
    const event = { ...body, id: newId(), propertyId: eventsPath[1], occurredAt: body.eventDate ? new Date(body.eventDate).toISOString() : now(), user: userView(state.users[0]) };
    delete event.eventDate;
    state.events.push(event);
    return event;
  }
  if (path === "/reports/profit" && method === "get") return dashboardSummary(state);
  if (path === "/reports/expenses" && method === "get") {
    const groups = new Map<string, any>();
    for (const expense of state.expenses) {
      const key = `${expense.category}|${expense.status}`;
      const current = groups.get(key) ?? { category: expense.category, status: expense.status, _sum: { amount: 0 }, _count: { id: 0 } };
      current._sum.amount += money(expense.amount);
      current._count.id += 1;
      groups.set(key, current);
    }
    return [...groups.values()];
  }
  if (path === "/reports/profit.csv" && method === "get") {
    const report = dashboardSummary(state);
    const lines = ["codigo;imovel;custo_total;venda;lucro_liquido;roi", ...report.operations.map((item) => `${item.code};${item.title};${item.costTotal.toFixed(2)};${item.sale.toFixed(2)};${item.netProfit.toFixed(2)};${item.roi.toFixed(2)}`)];
    const csv = `\uFEFF${lines.join("\n")}`;
    return typeof Blob !== "undefined" ? new Blob([csv], { type: "text/csv;charset=utf-8" }) : csv;
  }
  throw apiError(404, `Endpoint local não suportado: ${method.toUpperCase()} ${path}`);
}

export const demoAdapter: AxiosAdapter = async (
  config: InternalAxiosRequestConfig,
): Promise<AxiosResponse> => {
  try {
    const state = readState();
    const data = await dispatch(state, config);
    writeState(state);
    const response: AxiosResponse = {
      data,
      status: 200,
      statusText: "OK",
      headers: AxiosHeaders.from({
        "content-type": typeof Blob !== "undefined" && data instanceof Blob ? data.type : "application/json",
      }),
      config,
      request: undefined,
    };
    const validateStatus = config.validateStatus;
    if (validateStatus && !validateStatus(response.status)) {
      throw new AxiosError(
        `Request failed with status code ${response.status}`,
        AxiosError.ERR_BAD_REQUEST,
        config,
        undefined,
        response,
      );
    }
    return response;
  } catch (error) {
    if (error instanceof AxiosError) throw error;
    if (typeof error === "object" && error !== null && "status" in error) {
      const demoError = error as { status: number; statusText: string; data: unknown };
      const response: AxiosResponse = {
        data: demoError.data,
        status: demoError.status,
        statusText: demoError.statusText,
        headers: AxiosHeaders.from({ "content-type": "application/json" }),
        config,
        request: undefined,
      };
      throw new AxiosError(
        typeof (demoError.data as any)?.message === "string"
          ? (demoError.data as any).message
          : `Local demonstration request failed (${demoError.status})`,
        demoError.status >= 500 ? AxiosError.ERR_BAD_RESPONSE : AxiosError.ERR_BAD_REQUEST,
        config,
        undefined,
        response,
      );
    }
    throw new AxiosError(
      `Local demonstration request failed: ${errorMessage(error)}`,
      AxiosError.ERR_BAD_RESPONSE,
      config,
    );
  }
};

