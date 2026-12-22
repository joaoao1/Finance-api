package autenticacao

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parâmetros do Argon2id recomendados pela OWASP. Eles ficam gravados em cada
// hash, então podem mudar no futuro sem invalidar as senhas existentes.
const (
	argonMemoriaKiB = 19 * 1024
	argonIteracoes  = 2
	argonThreads    = 1
	tamanhoSal      = 16
	tamanhoChave    = 32
)

var errHashInvalido = errors.New("hash de senha em formato inválido")

func gerarHash(senha string) string {
	sal := make([]byte, tamanhoSal)
	rand.Read(sal) // nunca retorna erro
	chave := argon2.IDKey([]byte(senha), sal, argonIteracoes, argonMemoriaKiB, argonThreads, tamanhoChave)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoriaKiB, argonIteracoes, argonThreads,
		base64.RawStdEncoding.EncodeToString(sal), base64.RawStdEncoding.EncodeToString(chave))
}

func senhaConfere(senha, hash string) (bool, error) {
	partes := strings.Split(hash, "$")
	if len(partes) != 6 || partes[1] != "argon2id" || partes[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errHashInvalido
	}
	var memoria, iteracoes uint32
	var threads uint8
	if _, err := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &memoria, &iteracoes, &threads); err != nil {
		return false, errHashInvalido
	}
	sal, errSal := base64.RawStdEncoding.DecodeString(partes[4])
	chave, errChave := base64.RawStdEncoding.DecodeString(partes[5])
	if errSal != nil || errChave != nil || len(chave) == 0 || iteracoes == 0 || threads == 0 {
		return false, errHashInvalido
	}
	calculada := argon2.IDKey([]byte(senha), sal, iteracoes, memoria, threads, uint32(len(chave)))
	// Comparação em tempo constante, para não dar pistas sobre a chave.
	return subtle.ConstantTimeCompare(calculada, chave) == 1, nil
}
