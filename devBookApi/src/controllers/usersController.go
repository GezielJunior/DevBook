package controllers

import (
	"net/http"
)

// CreateUser cria um novo usuário no banco de dados
func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Criando usuário"))
}

// SearchUsers busca todos os usuários no banco de dados
func SearchUsers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Buscando usuários"))
}

// SearchUser busca um usuário no banco de dados
func SearchUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Buscando usuário"))
}

// UpdateUser atualiza um usuário no banco de dados
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Atualizando usuário"))
}

// DeleteUser deleta um usuário no banco de dados
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Deletando usuário"))
}
