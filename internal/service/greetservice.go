package service

// GreetService is exposed to the frontend through Wails bindings. New backend
// capabilities follow the same shape: one struct per domain in this package,
// registered in internal/app.
type GreetService struct{}

func (g *GreetService) Greet(name string) string {
	return "Hello " + name + "!"
}
