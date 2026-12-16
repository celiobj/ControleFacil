package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type defaultChecklistItem struct {
	phase       string
	stage       string
	task        string
	responsible string
}

var defaultChecklistItems = []defaultChecklistItem{
	{"ANTES DO LANCE", "Conferência", "Conferir número do imóvel CAIXA", "Comprador"},
	{"ANTES DO LANCE", "Conferência", "Conferir matrícula, endereço e áreas", "Comprador"},
	{"ANTES DO LANCE", "Edital", "Revisar prazos, comissão, condições de pagamento e responsabilidades por débitos", "Comprador / Advogado"},
	{"ANTES DO LANCE", "Vistoria", "Confirmar se há visitação e as condições para vistoria presencial", "Comprador / Corretor"},
	{"ANTES DO LANCE", "Jurídico", "Solicitar matrícula atualizada", "Advogado"},
	{"ANTES DO LANCE", "Jurídico", "Verificar penhoras, hipotecas, indisponibilidades e gravames", "Advogado"},
	{"ANTES DO LANCE", "Jurídico", "Pesquisar processos relacionados ao imóvel e ocupante", "Advogado"},
	{"ANTES DO LANCE", "Condomínio", "Solicitar declaração de débitos condominiais", "Comprador / Corretor"},
	{"ANTES DO LANCE", "Condomínio", "Verificar extras extraordinárias e cobranças futuras", "Comprador / Corretor"},
	{"ANTES DO LANCE", "Prefeitura", "Consultar IPTU e débitos municipais", "Comprador / Despachante"},
	{"ANTES DO LANCE", "Prefeitura", "Conferir cadastro e área do imóvel", "Comprador / Despachante"},
	{"ANTES DO LANCE", "Tributário", "Estimar ITBI", "Comprador / Despachante"},
	{"ANTES DO LANCE", "Vistoria", "Verificar estado físico do imóvel", "Engenheiro / Arquiteto"},
	{"ANTES DO LANCE", "Vistoria", "Estimar custo da reforma", "Engenheiro / Arquiteto"},
	{"ANTES DO LANCE", "Ocupação", "Confirmar se o imóvel está vazio ou ocupado", "Corretor / Advogado"},
	{"ANTES DO LANCE", "Financeiro", "Levantar preço de mercado e preço provável de revenda", "Corretor"},
	{"ANTES DO LANCE", "Financeiro", "Calcular investimento total projetado", "Comprador"},
	{"ANTES DO LANCE", "Financeiro", "Definir lance ideal, máximo aceitável e limite absoluto", "Comprador"},
	{"ANTES DO LANCE", "Financiamento/FGTS", "Confirmar previamente eventual financiamento/FGTS com CAIXA", "CAIXA / CCA"},
	{"ARREMATAÇÃO", "Leilão", "Registrar comprovante do lance vencedor", "Comprador"},
	{"ARREMATAÇÃO", "Documentação", "Guardar edital, termo e comunicações da arrematação", "Comprador"},
	{"ARREMATAÇÃO", "Pagamento", "Pagar comissão de 5% ao leiloeiro", "Comprador"},
	{"ARREMATAÇÃO", "CAIXA", "Acompanhar homologação da arrematação", "Comprador"},
	{"ARREMATAÇÃO", "CAIXA", "Acessar portal CAIXA e selecionar forma de pagamento", "Comprador"},
	{"PÓS-ARREMATAÇÃO", "CAIXA", "Selecionar agência de contratação", "Comprador"},
	{"PÓS-ARREMATAÇÃO", "CAIXA", "Selecionar corretor/imobiliária credenciada CAIXA", "Comprador"},
	{"PÓS-ARREMATAÇÃO", "Pagamento", "Emitir boleto conforme orientação da CAIXA", "Comprador / Corretor"},
	{"PÓS-ARREMATAÇÃO", "Pagamento", "Pagar recursos próprios dentro do prazo do edital", "Comprador"},
	{"PÓS-ARREMATAÇÃO", "Documentação", "Receber documentação da CAIXA", "Corretor / CAIXA"},
	{"PÓS-ARREMATAÇÃO", "Escritura", "Contratar tabelião e providenciar escritura, quando aplicável", "Tabelião"},
	{"PÓS-ARREMATAÇÃO", "ITBI", "Solicitar e pagar ITBI", "Comprador / Despachante"},
	{"PÓS-ARREMATAÇÃO", "Registro", "Protocolar escritura/contrato no Registro de Imóveis", "Comprador / Despachante"},
	{"PÓS-ARREMATAÇÃO", "Registro", "Obter matrícula atualizada com transferência para o comprador", "Cartório"},
	{"PÓS-ARREMATAÇÃO", "Prefeitura", "Atualizar proprietário no cadastro municipal", "Comprador / Despachante"},
	{"PÓS-ARREMATAÇÃO", "Condomínio", "Atualizar cadastro do proprietário no condomínio", "Comprador / Corretor"},
	{"PÓS-ARREMATAÇÃO", "Imóvel vazio", "Receber chaves e realizar vistoria inicial", "Comprador / Corretor"},
	{"POSSE", "Imóvel vazio", "Trocar fechaduras e assumir controle do imóvel", "Comprador"},
	{"POSSE", "Imóvel", "Fotografar o imóvel", "Comprador"},
	{"POSSE", "Serviços", "Atualizar cadastro de água", "Comprador"},
	{"POSSE", "Serviços", "Atualizar cadastro de energia", "Comprador"},
	{"POSSE", "Encargos", "Verificar débitos de condomínio", "Comprador"},
	{"POSSE", "Encargos", "Verificar débitos de IPTU", "Comprador"},
	{"POSSE", "Imóvel ocupado", "Não realizar retirada por conta própria", "Comprador"},
	{"POSSE", "Imóvel ocupado", "Analisar estratégia de desocupação com advogado", "Advogado"},
	{"POSSE", "Imóvel ocupado", "Tentar solução amigável, se juridicamente adequada", "Advogado"},
	{"POSSE", "Imóvel ocupado", "Ajuizar medida judicial, se necessária", "Advogado"},
	{"REFORMA", "Planejamento", "Elaborar orçamento e escopo da reforma", "Engenheiro / Arquiteto"},
	{"REFORMA", "Execução", "Contratar mão de obra", "Comprador"},
	{"REFORMA", "Execução", "Executar reforma", "Prestadores"},
	{"REFORMA", "Finalização", "Fazer limpeza e preparação para venda", "Prestadores"},
	{"VENDA", "Mercado", "Atualizar avaliação de mercado após reforma", "Corretor"},
	{"VENDA", "Financeiro", "Definir preço de anúncio e preço mínimo", "Comprador / Corretor"},
	{"VENDA", "Tributário", "Calcular eventual ganho de capital e impostos", "Contador"},
	{"VENDA", "Comercial", "Publicar imóvel e conduzir visitas", "Corretor"},
	{"VENDA", "Fechamento", "Vender e receber recursos", "Comprador / Corretor"},
	{"VENDA", "Fechamento", "Quitar eventual financiamento e calcular lucro líquido", "Comprador / Contador"},
}

func ensureDefaultChecklist(ctx context.Context, tx pgx.Tx, propertyID string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO property_checklists (id, property_id, updated_at)
		VALUES ($1, $2, now())
		ON CONFLICT (property_id) DO NOTHING
	`, uuid.NewString(), propertyID)
	if err != nil {
		return fmt.Errorf("ensure property checklist: %w", err)
	}
	var checklistID string
	if err := tx.QueryRow(ctx, `
		SELECT id FROM property_checklists WHERE property_id = $1 FOR UPDATE
	`, propertyID).Scan(&checklistID); err != nil {
		return fmt.Errorf("lock property checklist: %w", err)
	}

	existing := make(map[string]struct{})
	lastSortOrder := -1
	rows, err := tx.Query(ctx, `
		SELECT phase, stage, task, sort_order
		FROM checklist_items
		WHERE checklist_id = $1
	`, checklistID)
	if err != nil {
		return fmt.Errorf("load checklist items: %w", err)
	}
	for rows.Next() {
		var phase, stage, task string
		var sortOrder int
		if err := rows.Scan(&phase, &stage, &task, &sortOrder); err != nil {
			rows.Close()
			return fmt.Errorf("scan checklist item: %w", err)
		}
		existing[checklistKey(phase, stage, task)] = struct{}{}
		if sortOrder > lastSortOrder {
			lastSortOrder = sortOrder
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate checklist items: %w", err)
	}
	rows.Close()

	missing := make([]defaultChecklistItem, 0)
	for _, item := range defaultChecklistItems {
		if _, exists := existing[checklistKey(item.phase, item.stage, item.task)]; !exists {
			missing = append(missing, item)
		}
	}
	if len(missing) == 0 {
		return nil
	}

	values := make([]string, 0, len(missing))
	args := make([]any, 0, len(missing)*9)
	for index, item := range missing {
		start := index*9 + 1
		values = append(values, fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, NULL, 'PENDENTE', $%d, $%d)",
			start, start+1, start+2, start+3, start+4, start+5, start+6, start+7, start+8,
		))
		args = append(args,
			uuid.NewString(), checklistID, item.phase, item.stage, item.task,
			item.stage, item.task, item.responsible, lastSortOrder+index+1,
		)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO checklist_items (
			id, checklist_id, phase, stage, task, category, title, description,
			status, responsible, sort_order
		)
		VALUES `+strings.Join(values, ", "), args...)
	if err != nil {
		return fmt.Errorf("insert default checklist items: %w", err)
	}
	return nil
}

func checklistKey(phase, stage, task string) string {
	return phase + "\x00" + stage + "\x00" + task
}
