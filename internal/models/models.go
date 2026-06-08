package models

// Struct untuk menyimpan data lapangan futsal/badminton/dll
type Field struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	PricePerHour int    `json:"price_per_hour"`
	Active       bool   `json:"active"`
}

// Struct untuk menyimpan data penyewa
type Renter struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// Struct untuk menyimpan data booking/pemesanan
type Booking struct {
	ID         int    `json:"id"`
	FieldID    int    `json:"field_id"`
	RenterID   int    `json:"renter_id"`
	Date       string `json:"date"`       
	StartHour  int    `json:"start_hour"` 
	Duration   int    `json:"duration"`   
	TotalPrice int    `json:"total_price"`
	Status     string `json:"status"` 
	CreatedAt  string `json:"created_at"`
}

// Struct utama untuk menyimpan seluruh data aplikasi
type DataStore struct {
	Fields        []Field   `json:"fields"`
	Renters       []Renter  `json:"renters"`
	Bookings      []Booking `json:"bookings"`
	NextFieldID   int       `json:"next_field_id"`
	NextRenterID  int       `json:"next_renter_id"`
	NextBookingID int       `json:"next_booking_id"`
}

// Struct untuk menampilkan slot jadwal yang tersedia
type AvailableSlot struct {
	FieldID   int    `json:"field_id"`
	FieldName string `json:"field_name"`
	Date      string `json:"date"`
	StartHour int    `json:"start_hour"`
	EndHour   int    `json:"end_hour"`
	Price     int    `json:"price"`
	Status    string `json:"status"`
}
