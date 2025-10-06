package models

// BrazilianBank represents a Brazilian bank with code and name
type BrazilianBank struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// GetBrazilianBanks returns the list of major Brazilian banks
func GetBrazilianBanks() []BrazilianBank {
	return []BrazilianBank{
		{"001", "Banco do Brasil S.A."},
		{"033", "Banco Santander (Brasil) S.A."},
		{"104", "Caixa Econômica Federal"},
		{"237", "Banco Bradesco S.A."},
		{"341", "Itaú Unibanco S.A."},
		{"260", "Nu Pagamentos S.A. (Nubank)"},
		{"323", "Mercado Pago - Conta do Mercado Livre"},
		{"290", "Pagseguro Internet S.A."},
		{"077", "Banco Inter S.A."},
		{"212", "Banco Original S.A."},
		{"336", "Banco C6 S.A."},
		{"422", "Banco Safra S.A."},
		{"633", "Banco Rendimento S.A."},
		{"208", "Banco BTG Pactual S.A."},
		{"655", "Banco Votorantim S.A."},
		{"041", "Banco do Estado do Rio Grande do Sul S.A."},
		{"070", "BRB - Banco de Brasília S.A."},
		{"085", "Cooperativa Central de Crédito Urbano - CECRED"},
		{"097", "Cooperativa Central de Crédito Noroeste Brasileiro Ltda."},
		{"136", "Cooperativa de Crédito Mútuo dos Despachantes de Trânsito de SC e RS"},
		{"151", "Nossa Caixa Nosso Banco S.A."},
		{"184", "Banco Itaú BBA S.A."},
		{"218", "Banco Bonsucesso S.A."},
		{"224", "Banco Fibra S.A."},
		{"233", "Banco Cifra S.A."},
		{"246", "Banco ABC Brasil S.A."},
		{"248", "Banco Boavista Interatlântico S.A."},
		{"254", "Paraná Banco S.A."},
		{"265", "Banco Fator S.A."},
		{"300", "Banco de la Nación Argentina"},
		{"318", "Banco BMG S.A."},
		{"320", "China Construction Bank (Brasil) Banco Múltiplo S.A."},
		{"356", "Banco Real S.A."},
	}
}

// ValidateBankCode checks if the provided bank code is valid
func ValidateBankCode(code string) bool {
	banks := GetBrazilianBanks()
	for _, bank := range banks {
		if bank.Code == code {
			return true
		}
	}
	return false
}

// GetBankNameByCode returns the bank name for a given bank code
func GetBankNameByCode(code string) string {
	banks := GetBrazilianBanks()
	for _, bank := range banks {
		if bank.Code == code {
			return bank.Name
		}
	}
	return ""
}
