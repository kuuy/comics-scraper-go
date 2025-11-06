package repositories

type SessionData struct {
  Login string `json:"login"`
  Token string `json:"token"`
}

type TokenInfo struct {
  AccessToken string `json:"access_token"`
  CsrfToken   int    `json:"csrf_token"`
  RefreshedAt int    `json:"refreshed_at"`
}
