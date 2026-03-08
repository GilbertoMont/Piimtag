package dto

type MeResponse struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Status   int    `json:"status"`
	UIDVets  string `json:"uid_vets,omitempty"`
	UserKind string `json:"user_kind,omitempty"`
}
