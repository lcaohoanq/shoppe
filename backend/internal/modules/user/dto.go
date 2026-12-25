package user

type patch struct {
	Name, Address, Phone, Gender *string
	PhoneNumber                  *string `json:"phone_number"`
	Birth                        *string `json:"date_of_birth"`
}

type passwordChange struct {
	Password string
	New      string `json:"new_password"`
}
