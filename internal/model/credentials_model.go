package model

type Credential struct {
	UserServiceAccount string `firestore:"user_service_account"`
	UserId             string `firestore:"user_id"`
	UserEmail          string `firestore:"user_email"`
	UserName           string `firestore:"user_name"`
	CollectionName     string `firestore:"collection_name"`
}

type UserServiceAccount struct {
	Type         string `json:"type"`
	ProjectId    string `json:"project_id"`
	PrivateKeyId string `json:"private_key_id"`
	PrivateKey   string `json:"private_key"`
	ClientEmail  string `json:"client_email"`
	ClientId     string `json:"client_id"`
	AuthUri      string `json:"auth_uri"`
	TokenUri     string `json:"token_uri"`
}
