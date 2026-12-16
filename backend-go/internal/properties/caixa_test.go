package properties

import (
	"strings"
	"testing"
)

func TestParseCaixaText(t *testing.T) {
	text := `# [Apartamento no Centro](https://example.test/property)
Tipo de imóvel: Apartamento
Leilão SFI
Número do imóvel: 123456
Endereço: Rua das Flores, N. 42 Bloco B, Centro - CEP: 30123-456, Belo Horizonte - Minas Gerais
Baixar matrícula do imóvel
Matrícula(s): 98765
Área total = 72,50
Área privativa = 55,25
Descrição: Apartamento em excelente estado...
FORMAS DE PAGAMENTO ACEITAS:
À vista e financiamento.`

	result, err := ParseCaixaText(text)
	if err != nil {
		t.Fatalf("ParseCaixaText returned error: %v", err)
	}
	if result.Title != "Apartamento no Centro - Bloco B" {
		t.Errorf("Title = %q", result.Title)
	}
	if result.Type != "APARTAMENTO" || result.NegotiationType != "LEILAO_SFI" {
		t.Errorf("type/negotiation = %q/%q", result.Type, result.NegotiationType)
	}
	if result.Address != "Rua das Flores" || result.Number != "42" || result.Complement != "Bloco B" {
		t.Errorf("address fields = %#v", result)
	}
	if result.Neighborhood != "Centro" || result.City != "Belo Horizonte" || result.State != "MG" {
		t.Errorf("location fields = %#v", result)
	}
	if result.TotalArea != "72.5" || result.BuiltArea != "55.25" || result.RegistryNumber != "98765" {
		t.Errorf("property details = %#v", result)
	}
	if result.Description != "Apartamento em excelente estado." {
		t.Errorf("Description = %q", result.Description)
	}
	if !strings.Contains(result.Notes, "Área privativa CAIXA: 55,25 m²") ||
		!strings.Contains(result.Notes, "Condições e despesas CAIXA: À vista e financiamento.") {
		t.Errorf("Notes = %q", result.Notes)
	}
	if result.Status != "EM_ANALISE" || result.NegotiationDeadline != "" {
		t.Errorf("defaults = %#v", result)
	}
}

func TestParseCaixaTextRejectsBlankAndUnrecognizedAddress(t *testing.T) {
	if _, err := ParseCaixaText(" \n"); err == nil || err.Error() != "Cole o texto do anúncio da CAIXA." {
		t.Fatalf("blank input error = %v", err)
	}
	if _, err := ParseCaixaText("Anúncio sem endereço"); err == nil ||
		err.Error() != "Não foi possível identificar o título e o endereço. Cole o texto completo do anúncio." {
		t.Fatalf("unrecognized input error = %v", err)
	}
}

func TestParseCaixaTextEnforcesJavaScriptCharacterLimit(t *testing.T) {
	if _, err := ParseCaixaText("😀" + strings.Repeat("a", 29_998)); err == nil ||
		err.Error() != "Não foi possível identificar o título e o endereço. Cole o texto completo do anúncio." {
		t.Fatalf("30,000 UTF-16 code units should reach address validation: %v", err)
	}
	if _, err := ParseCaixaText(strings.Repeat("a", 30_001)); err == nil ||
		err.Error() != "O texto colado excede o limite permitido." {
		t.Fatalf("oversized input error = %v", err)
	}
}
