package officer

type RequestOfficer struct {
	Name     string `json:"name" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RequestUpdateOfficer struct {
	Name     string `json:"name" binding:"required"`
	Username string `json:"username" binding:"required"`
}

type RequestUpdatePassword struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}
