package domain

type Config struct {
	SocketHost string `json:"socket_host"`
	SocketPort int    `json:"socket_port"`
	DBPath     string `json:"db_path"`
	Username   string `json:"username"`
	Password   string `json:"password_hash"`
}
