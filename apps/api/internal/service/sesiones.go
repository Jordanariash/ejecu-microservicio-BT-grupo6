package service

import (
	"context"
	"errors"
	"fmt"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/store"

	"golang.org/x/crypto/bcrypt"
)

var ErrCredencialesInvalidas = errors.New("correo o clave incorrectos")

type Sesiones struct {
	baseDatos *store.BaseDatos
	emisor    *auth.EmisorJWT
}

type SesionIniciada struct {
	ID       string
	Correo   string
	Rol      string
	Permisos []string
	Token    string
}

func NuevasSesiones(baseDatos *store.BaseDatos, emisor *auth.EmisorJWT) *Sesiones {
	return &Sesiones{baseDatos: baseDatos, emisor: emisor}
}

func (s *Sesiones) Iniciar(ctx context.Context, correo, clave string) (SesionIniciada, error) {
	usuario, err := s.baseDatos.BuscarUsuarioParaLogin(ctx, correo)
	if errors.Is(err, store.ErrUsuarioNoEncontrado) {
		return SesionIniciada{}, ErrCredencialesInvalidas
	}
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("buscar usuario para iniciar sesión: %w", err)
	}

	if !usuario.Activo || bcrypt.CompareHashAndPassword([]byte(usuario.ClaveHash), []byte(clave)) != nil {
		return SesionIniciada{}, ErrCredencialesInvalidas
	}

	permisos, err := s.baseDatos.ListarPermisosDelRol(ctx, usuario.RolID)
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("listar permisos para iniciar sesión: %w", err)
	}
	if permisos == nil {
		permisos = []string{}
	}

	id := usuario.ID.String()
	token, err := s.emisor.FirmarSesion(id, usuario.Correo, usuario.Rol, permisos)
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("firmar token de sesión: %w", err)
	}

	return SesionIniciada{ID: id, Correo: usuario.Correo, Rol: usuario.Rol, Permisos: permisos, Token: token}, nil
}
