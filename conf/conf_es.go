// conf/conf_es.go
package conf

import "fmt"

type ES struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Addr     string `yaml:"addr"`
	IsHttps  bool   `yaml:"is_https"`
	Enable   bool   `yaml:"enable"`
}

func (e ES) Url() string {
	if e.IsHttps {
		return fmt.Sprintf("https://%s", e.Addr)
	}
	return fmt.Sprintf("http://%s", e.Addr)
}
