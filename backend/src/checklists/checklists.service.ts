import {
  Inject,
  Injectable,
  NotFoundException,
} from "@nestjs/common";
import { ChecklistItemStatus } from "@prisma/client";
import { PrismaService } from "../prisma.service";

const checklistRows: [string, string, string, string][] = [
  [
    "ANTES DO LANCE",
    "Conferência",
    "Conferir número do imóvel CAIXA",
    "Comprador",
  ],
  [
    "ANTES DO LANCE",
    "Conferência",
    "Conferir matrícula, endereço e áreas",
    "Comprador",
  ],
  [
    "ANTES DO LANCE",
    "Edital",
    "Revisar prazos, comissão, condições de pagamento e responsabilidades por débitos",
    "Comprador / Advogado",
  ],
  [
    "ANTES DO LANCE",
    "Vistoria",
    "Confirmar se há visitação e as condições para vistoria presencial",
    "Comprador / Corretor",
  ],
  ["ANTES DO LANCE", "Jurídico", "Solicitar matrícula atualizada", "Advogado"],
  [
    "ANTES DO LANCE",
    "Jurídico",
    "Verificar penhoras, hipotecas, indisponibilidades e gravames",
    "Advogado",
  ],
  [
    "ANTES DO LANCE",
    "Jurídico",
    "Pesquisar processos relacionados ao imóvel e ocupante",
    "Advogado",
  ],
  [
    "ANTES DO LANCE",
    "Condomínio",
    "Solicitar declaração de débitos condominiais",
    "Comprador / Corretor",
  ],
  [
    "ANTES DO LANCE",
    "Condomínio",
    "Verificar extras extraordinárias e cobranças futuras",
    "Comprador / Corretor",
  ],
  [
    "ANTES DO LANCE",
    "Prefeitura",
    "Consultar IPTU e débitos municipais",
    "Comprador / Despachante",
  ],
  [
    "ANTES DO LANCE",
    "Prefeitura",
    "Conferir cadastro e área do imóvel",
    "Comprador / Despachante",
  ],
  ["ANTES DO LANCE", "Tributário", "Estimar ITBI", "Comprador / Despachante"],
  [
    "ANTES DO LANCE",
    "Vistoria",
    "Verificar estado físico do imóvel",
    "Engenheiro / Arquiteto",
  ],
  [
    "ANTES DO LANCE",
    "Vistoria",
    "Estimar custo da reforma",
    "Engenheiro / Arquiteto",
  ],
  [
    "ANTES DO LANCE",
    "Ocupação",
    "Confirmar se o imóvel está vazio ou ocupado",
    "Corretor / Advogado",
  ],
  [
    "ANTES DO LANCE",
    "Financeiro",
    "Levantar preço de mercado e preço provável de revenda",
    "Corretor",
  ],
  [
    "ANTES DO LANCE",
    "Financeiro",
    "Calcular investimento total projetado",
    "Comprador",
  ],
  [
    "ANTES DO LANCE",
    "Financeiro",
    "Definir lance ideal, máximo aceitável e limite absoluto",
    "Comprador",
  ],
  [
    "ANTES DO LANCE",
    "Financiamento/FGTS",
    "Confirmar previamente eventual financiamento/FGTS com CAIXA",
    "CAIXA / CCA",
  ],
  [
    "ARREMATAÇÃO",
    "Leilão",
    "Registrar comprovante do lance vencedor",
    "Comprador",
  ],
  [
    "ARREMATAÇÃO",
    "Documentação",
    "Guardar edital, termo e comunicações da arrematação",
    "Comprador",
  ],
  [
    "ARREMATAÇÃO",
    "Pagamento",
    "Pagar comissão de 5% ao leiloeiro",
    "Comprador",
  ],
  [
    "ARREMATAÇÃO",
    "CAIXA",
    "Acompanhar homologação da arrematação",
    "Comprador",
  ],
  [
    "ARREMATAÇÃO",
    "CAIXA",
    "Acessar portal CAIXA e selecionar forma de pagamento",
    "Comprador",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "CAIXA",
    "Selecionar agência de contratação",
    "Comprador",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "CAIXA",
    "Selecionar corretor/imobiliária credenciada CAIXA",
    "Comprador",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Pagamento",
    "Emitir boleto conforme orientação da CAIXA",
    "Comprador / Corretor",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Pagamento",
    "Pagar recursos próprios dentro do prazo do edital",
    "Comprador",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Documentação",
    "Receber documentação da CAIXA",
    "Corretor / CAIXA",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Escritura",
    "Contratar tabelião e providenciar escritura, quando aplicável",
    "Tabelião",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "ITBI",
    "Solicitar e pagar ITBI",
    "Comprador / Despachante",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Registro",
    "Protocolar escritura/contrato no Registro de Imóveis",
    "Comprador / Despachante",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Registro",
    "Obter matrícula atualizada com transferência para o comprador",
    "Cartório",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Prefeitura",
    "Atualizar proprietário no cadastro municipal",
    "Comprador / Despachante",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Condomínio",
    "Atualizar cadastro do proprietário no condomínio",
    "Comprador / Corretor",
  ],
  [
    "PÓS-ARREMATAÇÃO",
    "Imóvel vazio",
    "Receber chaves e realizar vistoria inicial",
    "Comprador / Corretor",
  ],
  [
    "POSSE",
    "Imóvel vazio",
    "Trocar fechaduras e assumir controle do imóvel",
    "Comprador",
  ],
  ["POSSE", "Imóvel", "Fotografar o imóvel", "Comprador"],
  ["POSSE", "Serviços", "Atualizar cadastro de água", "Comprador"],
  ["POSSE", "Serviços", "Atualizar cadastro de energia", "Comprador"],
  ["POSSE", "Encargos", "Verificar débitos de condomínio", "Comprador"],
  ["POSSE", "Encargos", "Verificar débitos de IPTU", "Comprador"],
  [
    "POSSE",
    "Imóvel ocupado",
    "Não realizar retirada por conta própria",
    "Comprador",
  ],
  [
    "POSSE",
    "Imóvel ocupado",
    "Analisar estratégia de desocupação com advogado",
    "Advogado",
  ],
  [
    "POSSE",
    "Imóvel ocupado",
    "Tentar solução amigável, se juridicamente adequada",
    "Advogado",
  ],
  [
    "POSSE",
    "Imóvel ocupado",
    "Ajuizar medida judicial, se necessária",
    "Advogado",
  ],
  [
    "REFORMA",
    "Planejamento",
    "Elaborar orçamento e escopo da reforma",
    "Engenheiro / Arquiteto",
  ],
  ["REFORMA", "Execução", "Contratar mão de obra", "Comprador"],
  ["REFORMA", "Execução", "Executar reforma", "Prestadores"],
  [
    "REFORMA",
    "Finalização",
    "Fazer limpeza e preparação para venda",
    "Prestadores",
  ],
  [
    "VENDA",
    "Mercado",
    "Atualizar avaliação de mercado após reforma",
    "Corretor",
  ],
  [
    "VENDA",
    "Financeiro",
    "Definir preço de anúncio e preço mínimo",
    "Comprador / Corretor",
  ],
  [
    "VENDA",
    "Tributário",
    "Calcular eventual ganho de capital e impostos",
    "Contador",
  ],
  ["VENDA", "Comercial", "Publicar imóvel e conduzir visitas", "Corretor"],
  ["VENDA", "Fechamento", "Vender e receber recursos", "Comprador / Corretor"],
  [
    "VENDA",
    "Fechamento",
    "Quitar eventual financiamento e calcular lucro líquido",
    "Comprador / Contador",
  ],
];

const defaultItems = checklistRows.map(
  ([phase, stage, task, responsible], sortOrder) => ({
    phase,
    stage,
    task,
    responsible,
    category: stage,
    title: task,
    description: null,
    sortOrder,
  }),
);

@Injectable()
export class ChecklistsService {
  constructor(@Inject(PrismaService) private readonly prisma: PrismaService) {}
  async findForProperty(propertyId: string) {
    const property = await this.prisma.property.findUnique({ where: { id: propertyId } });
    if (!property) throw new NotFoundException("Imóvel não encontrado");
    const checklist = await this.prisma.propertyChecklist.findUnique({
      where: { propertyId },
      include: {
        items: {
          orderBy: { sortOrder: "asc" },
          include: { responsibleUser: { select: { id: true, name: true } } },
        },
      },
    });
    return checklist ? this.withProgress(checklist) : null;
  }
  async ensure(propertyId: string) {
    const property = await this.prisma.property.findUnique({
      where: { id: propertyId },
    });
    if (!property) throw new NotFoundException("Imóvel não encontrado");
    let checklist = await this.prisma.propertyChecklist.findUnique({
      where: { propertyId },
      include: {
        items: {
          orderBy: { sortOrder: "asc" },
          include: { responsibleUser: { select: { id: true, name: true } } },
        },
      },
    });
    if (!checklist) {
      const checklistRecord = await this.prisma.propertyChecklist.create({
        data: { propertyId },
      });
      await this.prisma.checklistItem.createMany({
        data: defaultItems.map((item) => ({
          ...item,
          checklistId: checklistRecord.id,
        })),
      });
      checklist = await this.prisma.propertyChecklist.findUniqueOrThrow({
        where: { id: checklistRecord.id },
        include: {
          items: {
            orderBy: { sortOrder: "asc" },
            include: { responsibleUser: { select: { id: true, name: true } } },
          },
        },
      });
    } else {
      const taskKey = (item: { phase: string; stage: string; task: string }) =>
        JSON.stringify([item.phase, item.stage, item.task]);
      const existingKeys = new Set(checklist.items.map(taskKey));
      const missingItems = defaultItems.filter(
        (item) => !existingKeys.has(taskKey(item)),
      );
      const lastSortOrder = checklist.items.reduce(
        (maximum, item) => Math.max(maximum, item.sortOrder),
        -1,
      );
      const checklistId = checklist.id;

      if (missingItems.length) {
        await this.prisma.checklistItem.createMany({
          data: missingItems.map((item, index) => ({
            ...item,
            checklistId,
            sortOrder: lastSortOrder + index + 1,
          })),
        });
        checklist = await this.prisma.propertyChecklist.findUniqueOrThrow({
          where: { id: checklistId },
          include: {
            items: {
              orderBy: { sortOrder: "asc" },
              include: { responsibleUser: { select: { id: true, name: true } } },
            },
          },
        });
      }
    }
    return this.withProgress(checklist);
  }
  private withProgress(checklist: any) {
    const applicable = checklist.items.filter(
      (item: any) => item.status !== "NAO_APLICAVEL",
    );
    const completed = applicable.filter(
      (item: any) => item.status === "CONCLUIDO",
    ).length;
    return {
      ...checklist,
      progress: {
        total: checklist.items.length,
        completed,
        percentage: applicable.length
          ? Math.round((completed / applicable.length) * 100)
          : 100,
      },
    };
  }
  async addItem(
    propertyId: string,
    data: {
      phase: string;
      stage: string;
      task: string;
      responsible?: string;
      responsibleUserId?: string | null;
      dueDate?: string;
      notes?: string;
    },
  ) {
    await this.ensure(propertyId);
    await this.ensureActiveUser(data.responsibleUserId);
    const checklist = await this.prisma.propertyChecklist.findUniqueOrThrow({
      where: { propertyId },
    });
    const last = await this.prisma.checklistItem.aggregate({
      where: { checklistId: checklist.id },
      _max: { sortOrder: true },
    });
    return this.prisma.checklistItem.create({
      data: {
        checklistId: checklist.id,
        phase: data.phase,
        stage: data.stage,
        task: data.task,
        category: data.stage,
        title: data.task,
        description: null,
        responsible: data.responsible,
        responsibleUserId: data.responsibleUserId,
        dueDate: data.dueDate ? new Date(data.dueDate) : undefined,
        notes: data.notes,
        sortOrder: (last._max.sortOrder ?? -1) + 1,
      },
    });
  }
  async updateItem(
    itemId: string,
    data: {
      status?: ChecklistItemStatus;
      responsible?: string;
      responsibleUserId?: string | null;
      dueDate?: string;
      notes?: string;
    },
  ) {
    if (data.responsibleUserId !== undefined && data.responsibleUserId !== null) {
      await this.ensureActiveUser(data.responsibleUserId);
    }
    const item = await this.prisma.checklistItem.findUnique({
      where: { id: itemId },
    });
    if (!item) throw new NotFoundException("Item do checklist não encontrado");
    const completedAt =
      data.status === "CONCLUIDO" ? new Date() : data.status ? null : undefined;
    return this.prisma.checklistItem.update({
      where: { id: itemId },
      data: {
        status: data.status,
        responsible: data.responsible,
        responsibleUserId: data.responsibleUserId,
        dueDate: data.dueDate ? new Date(data.dueDate) : undefined,
        notes: data.notes,
        completedAt,
      },
    });
  }

  private async ensureActiveUser(userId?: string | null) {
    if (!userId) return;
    const user = await this.prisma.user.findFirst({
      where: { id: userId, active: true },
      select: { id: true },
    });
    if (!user) throw new NotFoundException("Usuário ativo não encontrado");
  }
}
