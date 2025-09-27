package config

type global struct {
	App      app
	Server   server
	Debug    bool `env:"DEBUG" default:"false"`
	Database database
	Auth     auth
}

type app struct {
	Name    string
	Version string
}

type server struct {
	Port int `env:"PORT" default:"8080"`
}

type database struct {
	DSN string `env:"DATABASE_DSN"`
}

type auth struct {
	JWTSecret string `env:"JWT_SECRET"`
}
