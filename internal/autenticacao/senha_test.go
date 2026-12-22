package autenticacao

import (
	"strings"
	"testing"
)

func TestHashDeSenha(t *testing.T) {
	const senha = "uma senha com ç e 🔒"
	hash := gerarHash(senha)

	if strings.Contains(hash, senha) || hash == gerarHash(senha) {
		t.Error("o hash deve esconder a senha e usar um sal diferente a cada vez")
	}
	if confere, err := senhaConfere(senha, hash); err != nil || !confere {
		t.Errorf("senha correta: confere = %v, erro = %v", confere, err)
	}
	if confere, err := senhaConfere("outra senha", hash); err != nil || confere {
		t.Errorf("senha errada: confere = %v, erro = %v", confere, err)
	}
}

func TestHashInvalidoRetornaErro(t *testing.T) {
	for _, hash := range []string{"", "texto", "$argon2id$v=19$m=1,t=0,p=1$YQ$YQ", "$argon2id$v=19$m=1,t=1,p=1$YQ$"} {
		if confere, err := senhaConfere("senha", hash); err == nil || confere {
			t.Errorf("hash %q: confere = %v, erro = %v", hash, confere, err)
		}
	}
}
