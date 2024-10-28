package helpers

import (
	"text/template"
)

type Email struct {
	Name string
}

type ContactEmail struct {
	Contact   string
	Help      string
	Firstname string
	Surname   string
	EmailTo   string
	Phone     string
	Subject   string
	Message   string
}

type Item struct {
	Name        string `validate:"max=256"`
	Description string `validate:"max=1024"`
	Price       string `validate:"max=256"`
}

type PurchaseEmail struct {
	Lang                 string `validate:"min=2,max=5"`
	Fullname             string `validate:"max=128"`
	Email                string `validate:"email,max=256"`
	Url                  string `validate:"min=2"`
	HelpCenter           string `validate:"max=128"`
	Preferences          string `validate:"max=128"`
	Token                string `validate:"max=4084"`
	Payment_success      string `validate:"max=128"`
	Text_payment         string `validate:"max=128"`
	Invoice              string `validate:"max=128"`
	Billing_information  string `validate:"max=128"`
	Shipping_information string `validate:"max=128"`
	Item                 string `validate:"max=128"`
	Price                string `validate:"max=128"`
	Subtotal             string `validate:"max=128"`
	Tax                  string `validate:"max=128"`
	Total                string `validate:"max=128"`
	Footer               string `validate:"max=128"`
	ReceiptBtn           string `validate:"max=128"`
	Currency             string `validate:"max=16"`
	CurrencySymbol       string `validate:"max=8"`
	EventDescription     string `validate:"max=2048"`
	InvoiceID            string `validate:"max=16"`
	SubtotalNumber       string `validate:"max=128"`
	TaxNumber            string `validate:"max=128"`
	TotalNumber          string `validate:"max=128"`
	BillingName          string `validate:"max=128"`
	BillingAddress       string `validate:"max=256"`
	BillingCity          string `validate:"max=256"`
	BillingState         string `validate:"max=128"`
	BillingZipCode       string `validate:"max=128"`
	BillingCountry       string `validate:"max=128"`
	ShippingName         string `validate:"max=128"`
	ShippingAddress      string `validate:"max=256"`
	ShippingCity         string `validate:"max=256"`
	ShippingState        string `validate:"max=128"`
	ShippingZipCode      string `validate:"max=128"`
	ShippingCountry      string `validate:"max=128"`
	Items                string
}

type SaleEmail struct {
	Lang         string `validate:"min=2,max=5"`
	Promoter     string `validate:"max=256"`
	Fullname     string `validate:"max=128"`
	Email        string `validate:"email,max=256"`
	Token        string `validate:"max=4084"`
	Url          string `validate:"min=2"`
	HelpCenter   string `validate:"max=128"`
	Preferences  string `validate:"max=128"`
	Sale_success string `validate:"max=128"`
	Text_sale    string `validate:"max=128"`
	Total        string `validate:"max=128"`
	Footer       string `validate:"max=128"`
	ReceiptBtn   string `validate:"max=128"`
}

type PaymentEmail struct {
	Lang            string `validate:"min=2,max=5"`
	Promoter        string `validate:"max=256"`
	Fullname        string `validate:"max=128"`
	Email           string `validate:"email,max=256"`
	Token           string `validate:"max=4084"`
	Url             string `validate:"min=2"`
	HelpCenter      string `validate:"max=128"`
	Preferences     string `validate:"max=128"`
	Payment_success string `validate:"max=128"`
	Text_payment    string `validate:"max=128"`
	Total           string `validate:"max=128"`
	Footer          string `validate:"max=128"`
	ReceiptBtn      string `validate:"max=128"`
}

type InvitationEmail struct {
	Name        string
	Url         string
	Contact     string
	Promoter    string
	Help        string
	HelpCenter  string
	Preferences string
	Hi          string
	Copy        string
	Invite      string
	Invite1     string
	Invite2     string
	Invite3     string
	Invite4     string
	InviteBtn   string
}

type InvitationStoreEmail struct {
	Name         string
	Url          string
	Contact      string
	Promoter     string
	Help         string
	HelpCenter   string
	Preferences  string
	Hi           string
	Copy         string
	InviteStore  string
	InviteStore1 string
	Invite2      string
	Invite3      string
	Invite4      string
	InviteBtn    string
}

type ResetEmail struct {
	Name        string
	Url         string
	Contact     string
	Help        string
	HelpCenter  string
	Preferences string
	Hi          string
	Copy        string
	Reset       string
	Reset1      string
	Reset2      string
	Reset3      string
	ResetBtn    string
}

type ResetPasswordEmailData struct {
	Type      string // Tipo de correo (ej. "reset-password")
	Subject   string // Asunto del correo
	Name      string
	Email     string // Dirección de correo electrónico del destinatario
	URL       string // URL para el reseteo de contraseña
	TitleBody string // Título del cuerpo del correo
	Content1  string // Contenido del correo
}

type ResetPassword struct {
	Name        string
	Url         string
	Contact     string
	Help        string
	HelpCenter  string
	Preferences string
	Hi          string
	Copy        string
	Title_body  string
	Content_1   string
}

type RecoveryEmail struct {
	Name        string
	Url         string
	Contact     string
	Help        string
	HelpCenter  string
	Preferences string
	Hi          string
	Copy        string
	Reset       string
	Reset1      string
	Reset2      string
	Reset3      string
	ResetBtn    string
}

type TwoFaEmail struct {
	Name    string
	Code    string
	Contact string
	Help    string
	Hi      string
	Twofa   string
	Twofa1  string
	Twofa2  string
	Twofa3  string
}

type VCodeEmail struct {
	Name    string
	Code    string
	Contact string
	Help    string
	Hi      string
	VCode   string
	VCode1  string
	VCode2  string
}

type VerifiedEmail struct {
	Name      string
	Contact   string
	Help      string
	Hi        string
	Copy      string
	Verified  string
	Verified1 string
	Verified2 string
}

type WelcomeEmail struct {
	Name       string
	Url        string
	Contact    string
	Help       string
	Hi         string
	Copy       string
	WelcomeTo  string
	Welcome1   string
	Welcome2   string
	WelcomeBtn string
}

type WelcomeEmailPro struct {
	Name        string
	Url         string
	User        string
	Password    string
	Contact     string
	Help        string
	HelpCenter  string
	Preferences string
	Hi          string
	Copy        string
	WelcomeTo   string
	Welcome1    string
	Welcome2    string
	WelcomeMsg  string
	WelcomeBtn  string
}

type TicketEmail struct {
	Lang                 string
	Url                  string
	OwnerName            string
	TransferName         string
	Contact              string
	Help                 string
	HelpCenter           string
	Preferences          string
	Hi                   string
	Copy                 string
	Ticket               string
	TicketMsg            string
	TicketMsg1           string
	TicketMsg2           string
	TicketMsg3           string
	TicketMsg4           string
	TicketMsg5           string
	TicketMsg6           string
	TicketMsg7           string
	TicketMsg8           string
	Shipping_information string
	ShippingName         string
	ShippingAddress      string
	ShippingCity         string
	ShippingState        string
	ShippingZipCode      string
	ShippingCountry      string
	TicketUserTransfer   string
	TicketAcceptTransfer string
	TicketResaleTransfer string
	TicketBtnAccept      string
	TicketBtn            string
}

type TransactionsEmail struct {
	Lang               string
	Url                string
	Contact            string
	Help               string
	HelpCenter         string
	Preferences        string
	Hi                 string
	Copy               string
	TransactionConfirm string
	WithDrawConfirm    string
	TransactionMsg1    string
	TransactionMsg2    string
	TransactionMsg3    string
	Currency           string
	CurrencySymbol     string
	EventDescription   string
	InvoiceID          string
	SubtotalNumber     string
	TaxNumber          string
	TotalNumber        string
	Item               string
	Price              string
	Subtotal           string
	Tax                string
	Total              string
	Footer             string
	ReceiptBtn         string
	Items              string
}

func GetTemplate(data map[string]string) (*template.Template, error) {
	// Load template
	file := ""
	if data["type"] == "notification" {
		file = "templates/consultaDatos.html"
	}
	// Get File
	t, err := template.ParseFiles(file)
	if err != nil {
		return nil, err
	}

	return t, err
}

func GetTemplateData(data map[string]string) interface{} {
	var templateData interface{}

	if data["type"] == "contact" {
		templateData = getDataContactEmail(data)
	} else if data["type"] == "email" {
		///???
	} else if data["type"] == "invitation" {
		templateData = getDataInvitationEmail(data)
	} else if data["type"] == "notificarion" {
		templateData = getDataResetPasswordEmail(data)
	} else if data["type"] == "welcome_pro" {
		templateData = getDataWelcomeProEmail(data)
	}

	return templateData
}

func getDataContactEmail(data map[string]string) ContactEmail {
	return ContactEmail{
		Contact:   data["contact"],
		Help:      data["help"],
		Firstname: data["firstname"],
		Surname:   data["surname"],
		EmailTo:   data["email"],
		Phone:     data["phone"],
		Subject:   data["subject"],
		Message:   data["message"],
	}
}

func getDataInvitationEmail(data map[string]string) InvitationEmail {
	return InvitationEmail{
		Name:        data["name"],
		Url:         data["url"],
		Contact:     data["contact"],
		Promoter:    data["promoter"],
		HelpCenter:  data["helpcenter"],
		Preferences: data["preferences"],
		Hi:          data["hi"],
		Copy:        data["copy"],
		Invite:      data["invite"],
		Invite1:     data["invite1"],
		Invite2:     data["invite2"],
		Invite3:     data["invite3"],
		Invite4:     data["invite4"],
		InviteBtn:   data["inviteBtn"],
	}
}

func getDataInvitationStoreEmail(data map[string]string) InvitationStoreEmail {
	return InvitationStoreEmail{
		Name:         data["name"],
		Url:          data["url"],
		Contact:      data["contact"],
		Promoter:     data["promoter"],
		HelpCenter:   data["helpcenter"],
		Preferences:  data["preferences"],
		Hi:           data["hi"],
		Copy:         data["copy"],
		InviteStore:  data["invite_store"],
		InviteStore1: data["invite_store_1"],
		Invite2:      data["invite2"],
		Invite3:      data["invite3"],
		Invite4:      data["invite4"],
		InviteBtn:    data["invite_btn"],
	}
}

func getDataPurchaseEmail(data map[string]string) PurchaseEmail {
	return PurchaseEmail{
		Fullname:             data["name"],
		Email:                data["name"],
		Url:                  data["url"],
		HelpCenter:           data["helpcenter"],
		Preferences:          data["preferences"],
		Payment_success:      data["payment_success"],
		Text_payment:         data["text_payment"],
		Invoice:              data["invoice"],
		Billing_information:  data["billing_information"],
		Shipping_information: data["shipping_information"],
		Item:                 data["item"],
		Price:                data["price"],
		Subtotal:             data["subtotal"],
		Tax:                  data["tax"],
		Total:                data["total"],
		Footer:               data["footer"],
		ReceiptBtn:           data["receipt_btn"],
		Currency:             data["currency"],
		CurrencySymbol:       data["currencySymbol"],
		EventDescription:     data["eventDescription"],
		InvoiceID:            data["invoiceID"],
		SubtotalNumber:       data["subTotalNumber"],
		TaxNumber:            data["taxNumber"],
		TotalNumber:          data["totalNumber"],
		BillingName:          data["billingName"],
		BillingAddress:       data["billingAddress"],
		BillingCity:          data["billingCity"],
		BillingState:         data["billingState"],
		BillingZipCode:       data["billingZipCode"],
		BillingCountry:       data["billingCountry"],
		ShippingName:         data["shippingName"],
		ShippingAddress:      data["shippingAddress"],
		ShippingCity:         data["shippingCity"],
		ShippingState:        data["shippingState"],
		ShippingZipCode:      data["shippingZipCode"],
		ShippingCountry:      data["shippingCountry"],
		Items:                data["items"],
	}
}

func getDataSaleEmail(data map[string]string) SaleEmail {
	return SaleEmail{
		Fullname:     data["name"],
		Email:        data["email"],
		Url:          data["url"],
		HelpCenter:   data["helpcenter"],
		Preferences:  data["preferences"],
		Sale_success: data["sale_success"],
		Text_sale:    data["text_sale"],
		Total:        data["total"],
		Footer:       data["footer"],
		ReceiptBtn:   data["receipt_btn"],
	}
}

func getDataPaymentEmail(data map[string]string) PaymentEmail {
	return PaymentEmail{
		Fullname:        data["name"],
		Email:           data["email"],
		Url:             data["url"],
		HelpCenter:      data["helpcenter"],
		Preferences:     data["preferences"],
		Payment_success: data["payment_success"],
		Text_payment:    data["text_payment"],
		Total:           data["total"],
		Footer:          data["footer"],
		ReceiptBtn:      data["receipt_btn"],
	}
}

func getDataTransactionEmail(data map[string]string) TransactionsEmail {
	return TransactionsEmail{
		Url:                data["url"],
		HelpCenter:         data["helpcenter"],
		Preferences:        data["preferences"],
		TransactionConfirm: data["transactionConfirm"],
		WithDrawConfirm:    data["withDrawConfirm"],
		TransactionMsg1:    data["transactionMsg1"],
		TransactionMsg2:    data["transactionMsg2"],
		TransactionMsg3:    data["transactionMsg3"],
		Item:               data["item"],
		Price:              data["price"],
		Subtotal:           data["subtotal"],
		Tax:                data["tax"],
		Total:              data["total"],
		Footer:             data["footer"],
		ReceiptBtn:         data["receipt_btn"],
	}
}

func getDataTransactionCashlessEmail(data map[string]string) TransactionsEmail {
	return TransactionsEmail{
		Url:                data["url"],
		HelpCenter:         data["helpcenter"],
		Preferences:        data["preferences"],
		TransactionConfirm: data["transactionConfirm"],
		WithDrawConfirm:    data["withDrawConfirm"],
		TransactionMsg1:    data["transactionMsg1"],
		TransactionMsg2:    data["transactionMsg2"],
		TransactionMsg3:    data["transactionMsg3"],
		Currency:           data["currency"],
		CurrencySymbol:     data["currencySymbol"],
		EventDescription:   data["eventDescription"],
		InvoiceID:          data["invoiceID"],
		SubtotalNumber:     data["subTotalNumber"],
		TaxNumber:          data["taxNumber"],
		TotalNumber:        data["totalNumber"],
		Item:               data["item"],
		Price:              data["price"],
		Subtotal:           data["subtotal"],
		Tax:                data["tax"],
		Total:              data["total"],
		Footer:             data["footer"],
		ReceiptBtn:         data["receipt_btn"],
		Items:              data["items"],
	}
}

func getDataResetEmail(data map[string]string) ResetEmail {
	return ResetEmail{
		Name:        data["name"],
		Url:         data["url"],
		Contact:     data["contact"],
		Help:        data["help"],
		HelpCenter:  data["helpcenter"],
		Preferences: data["preferences"],
		Hi:          data["hi"],
		Copy:        data["copy"],
		Reset:       data["reset"],
		Reset1:      data["reset1"],
		Reset2:      data["reset2"],
		Reset3:      data["reset3"],
		ResetBtn:    data["resetBtn"],
	}
}

func getDataResetPassword(data map[string]string) ResetPassword {
	return ResetPassword{
		Name:        data["name"],
		Url:         data["url"],
		Contact:     data["contact"],
		Help:        data["help"],
		HelpCenter:  data["helpcenter"],
		Preferences: data["preferences"],
		Hi:          data["hi"],
		Copy:        data["copy"],
		Title_body:  data["title_body"],
		Content_1:   data["content_1"],
	}
}

func getDataTicketEmail(data map[string]string) TicketEmail {
	return TicketEmail{
		Url:                  data["url"],
		OwnerName:            data["name"],
		TransferName:         data["transfer_name"],
		Contact:              data["contact"],
		Help:                 data["help"],
		HelpCenter:           data["helpcenter"],
		Preferences:          data["preferences"],
		Hi:                   data["hi"],
		Copy:                 data["copy"],
		Ticket:               data["ticket"],
		TicketMsg:            data["ticketMsg"],
		TicketMsg1:           data["ticketMsg1"],
		TicketMsg2:           data["ticketMsg2"],
		TicketMsg3:           data["ticketMsg3"],
		TicketMsg4:           data["ticketMsg4"],
		TicketMsg5:           data["ticketMsg5"],
		TicketMsg6:           data["ticketMsg6"],
		TicketMsg7:           data["ticketMsg7"],
		TicketMsg8:           data["ticketMsg8"],
		Shipping_information: data["shipping_information"],
		ShippingName:         data["shippingName"],
		ShippingAddress:      data["shippingAddress"],
		ShippingCity:         data["shippingCity"],
		ShippingState:        data["shippingState"],
		ShippingZipCode:      data["shippingZipCode"],
		ShippingCountry:      data["shippingCountry"],
		TicketUserTransfer:   data["ticketUserTransfer"],
		TicketAcceptTransfer: data["ticketAcceptTransfer"],
		TicketResaleTransfer: data["ticketResaleTransfer"],
		TicketBtnAccept:      data["ticket_accept"],
		TicketBtn:            data["ticket_btn"],
	}
}

func getDataRecoveryEmail(data map[string]string) RecoveryEmail {
	return RecoveryEmail{
		Name:        data["name"],
		Url:         data["url"],
		Contact:     data["contact"],
		Help:        data["help"],
		HelpCenter:  data["helpcenter"],
		Preferences: data["preferences"],
		Hi:          data["hi"],
		Copy:        data["copy"],
		Reset:       data["reset"],
		Reset1:      data["reset1"],
		Reset2:      data["reset2"],
		Reset3:      data["reset3"],
		ResetBtn:    data["resetBtn"],
	}
}

func getDataTwoFaEmail(data map[string]string) TwoFaEmail {
	return TwoFaEmail{
		Name:    data["name"],
		Code:    data["code"],
		Contact: data["contact"],
		Help:    data["help"],
		Hi:      data["hi"],
		Twofa:   data["twofa"],
		Twofa1:  data["twofa1"],
		Twofa2:  data["twofa2"],
		Twofa3:  data["twofa3"],
	}
}

func getDataVCodeEmail(data map[string]string) VCodeEmail {
	return VCodeEmail{
		Name:    data["name"],
		Code:    data["code"],
		Contact: data["contact"],
		Help:    data["help"],
		Hi:      data["hi"],
		VCode:   data["vcode"],
		VCode1:  data["vcode1"],
		VCode2:  data["vcode2"],
	}
}

func getDataVerifiedEmail(data map[string]string) VerifiedEmail {
	return VerifiedEmail{
		Name:      data["name"],
		Contact:   data["contact"],
		Help:      data["help"],
		Hi:        data["hi"],
		Copy:      data["copy"],
		Verified:  data["verified"],
		Verified1: data["verified1"],
		Verified2: data["verified2"],
	}
}

func getDataWelcomeEmail(data map[string]string) WelcomeEmail {
	return WelcomeEmail{
		Name:       data["name"],
		Url:        data["url"],
		Contact:    data["contact"],
		Help:       data["help"],
		Hi:         data["hi"],
		Copy:       data["copy"],
		WelcomeTo:  data["welcomeTo"],
		Welcome1:   data["welcome1"],
		Welcome2:   data["welcome2"],
		WelcomeBtn: data["welcomeBtn"],
	}
}

func getDataWelcomeProEmail(data map[string]string) WelcomeEmailPro {
	return WelcomeEmailPro{
		Name:        data["name"],
		Url:         data["url"],
		User:        data["user"],
		Password:    data["password"],
		Contact:     data["contact"],
		Help:        data["help"],
		HelpCenter:  data["helpcenter"],
		Preferences: data["preferences"],
		Hi:          data["hi"],
		Copy:        data["copy"],
		WelcomeTo:   data["welcomeTo"],
		Welcome1:    data["welcome1"],
		Welcome2:    data["welcome2"],
		WelcomeMsg:  data["welcomeMsg"],
		WelcomeBtn:  data["welcomeBtn"],
	}
}

func getDataResetPasswordEmail(data map[string]string) ResetPasswordEmailData {
	return ResetPasswordEmailData{
		Type:      data["type"],
		Subject:   data["subject"],
		Name:      data["name"],
		Email:     data["email"],
		URL:       data["url"],
		TitleBody: data["title_body"],
		Content1:  data["content_1"],
	}
}
