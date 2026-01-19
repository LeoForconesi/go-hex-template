package user

/*
Un Value Object es un tipo que representa un valor con reglas, y su identidad depende del contenido.

Ejemplos:
Email (no es “string cualquiera”)
UserID (no es “string cualquiera”)
Age (o BirthDate) con validación
Money en sistemas financieros

¿Por qué sirve?
Porque evitás esto por todo el código:
“che, ¿validaste el email?”
“che, ¿normalizaste espacios?”
“che, ¿age no negativo?”
Lo encapsulás una sola vez.
*/

// domain/user/value_objects.go
type Email string

func NewEmail(raw string) (Email, error) {
	// trim, lower, validate regex simple
	// si invalido -> error de dominio
	return Email(normalized), nil
}

// Luego, tu entidad User puede tener:
//type User struct {
//    ID    UserID
//    Email Email
//}
//Beneficio: la entidad no acepta basura.
//Eso es muy SOLID (encapsulación + invariantes).
