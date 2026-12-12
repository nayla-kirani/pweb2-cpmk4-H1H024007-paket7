package models

import "time"

// USER: akun untuk autentikasi JWT
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Email        string    `gorm:"size:150;not null;uniqueIndex" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

// CUSTOMER: data nasabah bank sampah
type Customer struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	NoRekening  string       `gorm:"size:20;not null;uniqueIndex" json:"no_rekening"`
	Nama        string       `gorm:"size:120;not null" json:"nama"`
	Alamat      string       `gorm:"type:text" json:"alamat"`
	NoHP        string       `gorm:"size:20;not null" json:"no_hp"`
	Deposits    []Deposit    `gorm:"foreignKey:CustomerID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	Withdrawals []Withdrawal `gorm:"foreignKey:CustomerID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

func (Customer) TableName() string {
	return "customers"
}

// WASTE TYPE: jenis sampah dan harga per kilogram
type WasteType struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Nama       string    `gorm:"size:80;not null;uniqueIndex" json:"nama"`
	Satuan     string    `gorm:"size:10;not null;default:kg" json:"satuan"`
	HargaPerKg int64     `gorm:"not null;check:harga_per_kg > 0" json:"harga_per_kg"`
	Deposits   []Deposit `gorm:"foreignKey:WasteTypeID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (WasteType) TableName() string {
	return "waste_types"
}

// DEPOSIT: transaksi penyetoran sampah
type Deposit struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CustomerID  uint      `gorm:"not null;index" json:"customer_id"`
	WasteTypeID uint      `gorm:"not null;index" json:"waste_type_id"`
	BeratKg     float64   `gorm:"type:decimal(12,3);not null;check:berat_kg > 0" json:"berat_kg"`
	HargaPerKg  int64     `gorm:"not null;check:harga_per_kg > 0" json:"harga_per_kg"`
	Total       int64     `gorm:"not null;check:total >= 0" json:"total"`
	Tanggal     time.Time `gorm:"type:date;not null;index" json:"tanggal"`
	Keterangan  string    `gorm:"type:text" json:"keterangan"`

	Customer  Customer  `gorm:"foreignKey:CustomerID;references:ID" json:"customer,omitempty"`
	WasteType WasteType `gorm:"foreignKey:WasteTypeID;references:ID" json:"waste_type,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Deposit) TableName() string {
	return "deposits"
}

// WITHDRAWAL: transaksi penarikan saldo
type Withdrawal struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CustomerID uint      `gorm:"not null;index" json:"customer_id"`
	Nominal    int64     `gorm:"not null;check:nominal > 0" json:"nominal"`
	Tanggal    time.Time `gorm:"type:date;not null;index" json:"tanggal"`
	Keterangan string    `gorm:"type:text" json:"keterangan"`

	Customer Customer `gorm:"foreignKey:CustomerID;references:ID" json:"customer,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Withdrawal) TableName() string {
	return "withdrawals"
}
