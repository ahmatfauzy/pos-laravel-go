package commands

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
)

type SetupPOS struct{}

func (*SetupPOS) Name() string        { return "pos:setup" }
func (*SetupPOS) Description() string { return "Create the first business, outlet, and owner account" }

func (*SetupPOS) Run(ctx context.Context, c *console.Console) error {
	users, err := db.Table("users").Count(ctx)
	if err != nil {
		return err
	}
	if users > 0 {
		return fmt.Errorf("initial setup is closed because users already exist")
	}

	businessName, err := c.Ask(ctx, "Nama bisnis", console.Required())
	if err != nil {
		return err
	}
	outletName, err := c.Ask(ctx, "Nama outlet pertama", console.Required())
	if err != nil {
		return err
	}
	ownerName, err := c.Ask(ctx, "Nama pemilik", console.Required())
	if err != nil {
		return err
	}
	email, err := c.Ask(ctx, "Email pemilik", console.Required())
	if err != nil {
		return err
	}
	password, err := c.Secret(ctx, "Kata sandi pemilik (minimal 12 karakter)", console.Required())
	if err != nil {
		return err
	}

	email = strings.ToLower(strings.TrimSpace(email))
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("email pemilik tidak valid")
	}
	if utf8.RuneCountInString(ownerName) > 255 || utf8.RuneCountInString(businessName) > 255 || utf8.RuneCountInString(outletName) > 255 {
		return fmt.Errorf("nama terlalu panjang")
	}
	if len(password) < 12 || len(password) > 72 {
		return fmt.Errorf("kata sandi harus terdiri dari 12 sampai 72 byte")
	}

	confirmed, err := c.Confirm(ctx, "Buat bisnis dan akun owner ini?", true)
	if err != nil || !confirmed {
		return err
	}

	if err := seeders.SeedBase(ctx); err != nil {
		return err
	}
	ownerRole, err := model.Query[models.Role]().WhereEq("slug", "owner").First(ctx)
	if err != nil {
		return err
	}
	passwordHash, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		business := models.Business{Name: strings.TrimSpace(businessName)}
		if err := model.Create(ctx, &business); err != nil {
			return err
		}

		outlet := models.Outlet{
			BusinessID: business.ID,
			Code:       "MAIN",
			Name:       strings.TrimSpace(outletName),
			IsActive:   true,
		}
		if err := model.Create(ctx, &outlet); err != nil {
			return err
		}

		register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir 1", IsActive: true}
		if err := model.Create(ctx, &register); err != nil {
			return err
		}
		for _, method := range []models.PaymentMethod{
			{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true},
			{BusinessID: business.ID, Code: "qris", Name: "QRIS · dicatat manual", Kind: "manual", IsActive: true},
			{BusinessID: business.ID, Code: "bank-transfer", Name: "Transfer bank · dicatat manual", Kind: "manual", IsActive: true},
			{BusinessID: business.ID, Code: "debit-card", Name: "Kartu debit · dicatat manual", Kind: "manual", IsActive: true},
			{BusinessID: business.ID, Code: "credit-card", Name: "Kartu kredit · dicatat manual", Kind: "manual", IsActive: true},
		} {
			if err := model.Create(ctx, &method); err != nil {
				return err
			}
		}

		owner := models.User{
			Name:     strings.TrimSpace(ownerName),
			Email:    email,
			Password: passwordHash,
			IsActive: true,
		}
		if err := model.Create(ctx, &owner); err != nil {
			return err
		}

		assignment := models.UserRole{UserID: owner.ID, RoleID: ownerRole.ID}
		if err := model.Create(ctx, &assignment); err != nil {
			return err
		}

		membership := models.UserOutlet{UserID: owner.ID, OutletID: outlet.ID}
		if err := model.Create(ctx, &membership); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.Success("Bisnis, outlet, dan akun owner berhasil dibuat.")
	return nil
}
