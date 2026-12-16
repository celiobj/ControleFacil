package properties

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"controle-facil/backend-go/internal/model"

	"golang.org/x/text/unicode/norm"
)

var (
	caixaLinkPattern    = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	caixaHeadingPattern = regexp.MustCompile(`(?m)^[ \t]*#{1,6}[ \t]*`)
	caixaSpacesPattern  = regexp.MustCompile(`[ \t]+`)
	caixaNewlinePattern = regexp.MustCompile(`[ \t]*\n[ \t]*`)
	caixaAddressPattern = regexp.MustCompile(`^(.+?),\s*N\.\s*(\d+)(\s+.*?)?,\s*(.*?)\s*-\s*CEP:\s*([\d.-]+),\s*(.*?)\s*-\s*(.*?)$`)
	caixaAreaPattern    = regexp.MustCompile(`(?i)Área total\s*=\s*([\d.,]+)`)
	caixaPrivatePattern = regexp.MustCompile(`(?i)Área privativa\s*=\s*([\d.,]+)`)
	caixaStopWhitespace = regexp.MustCompile(`^[\s:]+`)
)

var caixaStateNames = map[string]string{
	"acre": "AC", "alagoas": "AL", "amapa": "AP", "amazonas": "AM",
	"bahia": "BA", "ceara": "CE", "distrito federal": "DF", "espirito santo": "ES",
	"goias": "GO", "maranhao": "MA", "mato grosso": "MT", "mato grosso do sul": "MS",
	"minas gerais": "MG", "para": "PA", "paraiba": "PB", "parana": "PR",
	"pernambuco": "PE", "piaui": "PI", "rio de janeiro": "RJ",
	"rio grande do norte": "RN", "rio grande do sul": "RS", "rondonia": "RO",
	"roraima": "RR", "santa catarina": "SC", "sao paulo": "SP",
	"sergipe": "SE", "tocantins": "TO",
}

var caixaNegotiationOptions = []struct {
	label string
	value string
}{
	{"Leilão SFI", "LEILAO_SFI"},
	{"Exercício de Direito de Preferência", "EXERCICIO_DIREITO_PREFERENCIA"},
	{"Licitação Aberta", "LICITACAO_ABERTA"},
	{"Venda Online", "VENDA_ONLINE"},
	{"Compra Direta", "COMPRA_DIRETA"},
}

func ParseCaixaText(text string) (model.CaixaPropertyImport, error) {
	if strings.TrimSpace(text) == "" {
		return model.CaixaPropertyImport{}, fmt.Errorf("Cole o texto do anúncio da CAIXA.")
	}
	if len(utf16.Encode([]rune(text))) > 30_000 {
		return model.CaixaPropertyImport{}, fmt.Errorf("O texto colado excede o limite permitido.")
	}

	normalizedText := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	normalizedText = caixaLinkPattern.ReplaceAllStringFunc(normalizedText, func(link string) string {
		match := caixaLinkPattern.FindStringSubmatch(link)
		return match[1] + "\n"
	})
	normalizedText = strings.ReplaceAll(normalizedText, "**", "")
	normalizedText = caixaHeadingPattern.ReplaceAllString(normalizedText, "")
	normalizedText = caixaSpacesPattern.ReplaceAllString(normalizedText, " ")
	normalizedText = caixaNewlinePattern.ReplaceAllString(normalizedText, "\n")
	normalizedText = strings.TrimSpace(normalizedText)
	lines := strings.Split(normalizedText, "\n")
	for index := range lines {
		lines[index] = strings.TrimSpace(lines[index])
	}

	title := ""
	for _, line := range lines {
		if line != "" {
			title = line
			break
		}
	}
	valueAfterLabel := func(label string) string {
		prefix := strings.ToLower(label) + ":"
		for _, line := range lines {
			if strings.HasPrefix(strings.ToLower(line), prefix) {
				return strings.TrimSpace(line[strings.Index(line, ":")+1:])
			}
		}
		return ""
	}
	blockAfter := func(label string, stopLabels []string) string {
		start := strings.Index(strings.ToLower(normalizedText), strings.ToLower(label))
		if start < 0 {
			return ""
		}
		valueStart := start + len(label)
		remainder := caixaStopWhitespace.ReplaceAllString(normalizedText[valueStart:], "")
		end := len(remainder)
		for _, stopLabel := range stopLabels {
			pattern := regexp.MustCompile(`(?i)\n\s*` + regexp.QuoteMeta(stopLabel))
			if match := pattern.FindStringIndex(remainder); match != nil && match[0] < end {
				end = match[0]
			}
		}
		return strings.TrimSpace(remainder[:end])
	}

	propertyType := strings.ToLower(valueAfterLabel("Tipo de imóvel"))
	typeName := "OUTRO"
	switch {
	case strings.Contains(propertyType, "apartamento"):
		typeName = "APARTAMENTO"
	case strings.Contains(propertyType, "casa"):
		typeName = "CASA"
	case strings.Contains(propertyType, "terreno"):
		typeName = "TERRENO"
	case strings.Contains(propertyType, "rural"):
		typeName = "RURAL"
	case strings.Contains(propertyType, "comercial"):
		typeName = "COMERCIAL"
	}

	negotiationLine := ""
	for _, line := range lines {
		for _, option := range caixaNegotiationOptions {
			if strings.HasPrefix(strings.ToLower(line), strings.ToLower(option.label)) {
				negotiationLine = line
				break
			}
		}
		if negotiationLine != "" {
			break
		}
	}
	negotiationType := ""
	for _, option := range caixaNegotiationOptions {
		if strings.HasPrefix(strings.ToLower(negotiationLine), strings.ToLower(option.label)) {
			negotiationType = option.value
			break
		}
	}

	addressText := blockAfter("Endereço:", []string{"Baixar matrícula do imóvel", "Descrição:"})
	addressText = regexp.MustCompile(`(?i)\nBaixar matrícula do imóvel\s*`).ReplaceAllString(addressText, "")
	addressParts := caixaAddressPattern.FindStringSubmatch(addressText)
	if title == "" || addressParts == nil {
		return model.CaixaPropertyImport{}, fmt.Errorf("Não foi possível identificar o título e o endereço. Cole o texto completo do anúncio.")
	}

	complement := strings.TrimSpace(addressParts[3])
	propertyTitle := title
	if complement != "" && !strings.Contains(strings.ToUpper(title), strings.ToUpper(complement)) {
		propertyTitle += " - " + complement
	}

	normalizeState := func(value string) string {
		normalized := norm.NFD.String(value)
		var result strings.Builder
		for _, character := range normalized {
			if !unicode.Is(unicode.Mn, character) {
				result.WriteRune(unicode.ToLower(character))
			}
		}
		return strings.TrimSpace(result.String())
	}
	state := addressParts[7]
	if abbreviation, exists := caixaStateNames[normalizeState(state)]; exists {
		state = abbreviation
	} else if len([]rune(state)) == 2 {
		state = strings.ToUpper(state)
	} else {
		state = ""
	}

	decimalValue := func(value string) string {
		if value == "" {
			return ""
		}
		normalized := strings.ReplaceAll(strings.ReplaceAll(value, ".", ""), ",", ".")
		number, err := strconv.ParseFloat(normalized, 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return ""
		}
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	totalAreaMatch := caixaAreaPattern.FindStringSubmatch(normalizedText)
	privateAreaMatch := caixaPrivatePattern.FindStringSubmatch(normalizedText)
	totalArea, privateArea, rawPrivateArea := "", "", ""
	if totalAreaMatch != nil {
		totalArea = decimalValue(totalAreaMatch[1])
	}
	if privateAreaMatch != nil {
		rawPrivateArea = privateAreaMatch[1]
		privateArea = decimalValue(privateAreaMatch[1])
	}
	appraisal := valueAfterLabel("Valor de avaliação")
	minimumSale := valueAfterLabel("Valor mínimo de venda")
	paymentTerms := blockAfter("FORMAS DE PAGAMENTO ACEITAS:", nil)

	var notes []string
	addNote := func(value string) {
		if value != "" {
			notes = append(notes, value)
		}
	}
	addNote(noteValue(valueAfterLabel("Número do imóvel"), "Código CAIXA: "))
	addNote(noteValue(appraisal, "Valor de avaliação: "))
	addNote(noteValue(strings.Replace(minimumSale, "( ", "(", 1), "Valor mínimo de venda: "))
	addNote(noteValue(valueAfterLabel("Quartos"), "Quartos: "))
	addNote(noteValue(valueAfterLabel("Comarca"), "Comarca: "))
	addNote(noteValue(valueAfterLabel("Ofício"), "Ofício: "))
	addNote(noteValue(valueAfterLabel("Inscrição imobiliária"), "Inscrição imobiliária: "))
	addNote(noteValue(valueAfterLabel("Averbação dos leilões negativos"), "Averbação dos leilões negativos: "))
	if privateArea != "" {
		addNote("Área privativa CAIXA: " + rawPrivateArea + " m²")
	}
	if paymentTerms != "" {
		addNote("Condições e despesas CAIXA: " + strings.Join(strings.Fields(paymentTerms), " "))
	}

	description := blockAfter("Descrição:", []string{"FORMAS DE PAGAMENTO ACEITAS:"})
	description = regexp.MustCompile(`(?:\.\s*)+$`).ReplaceAllString(description, ".")
	return model.CaixaPropertyImport{
		Title:               propertyTitle,
		Type:                typeName,
		NegotiationType:     negotiationType,
		NegotiationDeadline: "",
		Address:             strings.TrimSpace(addressParts[1]),
		Number:              strings.TrimSpace(addressParts[2]),
		Complement:          complement,
		Neighborhood:        strings.TrimSpace(addressParts[4]),
		ZipCode:             strings.TrimSpace(addressParts[5]),
		City:                strings.TrimSpace(addressParts[6]),
		State:               state,
		TotalArea:           totalArea,
		BuiltArea:           privateArea,
		RegistryNumber:      valueAfterLabel("Matrícula(s)"),
		Description:         description,
		Status:              "EM_ANALISE",
		Notes:               strings.Join(notes, "\n"),
	}, nil
}

func noteValue(value, label string) string {
	if value == "" {
		return ""
	}
	return label + value
}
