package auth

import (
	"errors"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// CostoHashClave es el factor de trabajo de bcrypt para las claves de usuario.
const CostoHashClave = 12

// MaxBytesClave es el límite de entrada de bcrypt: los bytes siguientes no se considerarían.
const MaxBytesClave = 72

var ErrClaveDemasiadoLarga = errors.New("la clave supera los 72 bytes que admite bcrypt")

// hashFicticio permite gastar el mismo tiempo cuando el correo no existe,
// para que la duración de la respuesta no revele qué cuentas están registradas.
// Se calcula en el primer uso para no retrasar el arranque.
var hashFicticio = sync.OnceValue(func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("clave-ficticia-sin-cuenta"), CostoHashClave)
	if err != nil {
		panic(err)
	}
	return hash
})

// GenerarHashClave calcula el hash bcrypt que se guarda en usuarios.clave_hash.
func GenerarHashClave(clave string) (string, error) {
	if len(clave) > MaxBytesClave {
		return "", ErrClaveDemasiadoLarga
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(clave), CostoHashClave)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CompararClave indica si la clave corresponde al hash. Una clave sobre el límite
// nunca coincide, porque ningún hash guardado pudo generarse a partir de ella.
func CompararClave(hash, clave string) bool {
	if len(clave) > MaxBytesClave {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(clave)) == nil
}

// GastarTiempoDeComparacion ejecuta una comparación descartable con el mismo costo
// que una real. Se usa cuando no hay un hash contra el cual comparar.
func GastarTiempoDeComparacion(clave string) {
	if len(clave) > MaxBytesClave {
		clave = clave[:MaxBytesClave]
	}
	_ = bcrypt.CompareHashAndPassword(hashFicticio(), []byte(clave))
}
