package dtos

type SupplierDto struct {
	Name         string `json:"name" binding:"required"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
	TaxNumber    string `json:"taxNumber"`
	PaymentTerms string `json:"paymentTerms"`
	BankDetails  string `json:"bankDetails"`
	Active       bool   `json:"active"`
}

type CustomerDto struct {
	Name      string `json:"name" binding:"required"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
	TaxNumber string `json:"taxNumber"`
	Active    bool   `json:"active"`
}
