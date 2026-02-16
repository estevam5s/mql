#!/bin/bash

# ============================================
# Script de Automação - Sistema de Restaurante
# ============================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../../" && pwd)"
MQL_SHELL="$PROJECT_ROOT/shell"
DB_NAME="restaurante"

echo "=========================================="
echo "  SISTEMA DE PEDIDOS DE RESTAURANTE"
echo "=========================================="
echo ""

# Função para executar comandos MQL
execute_mql() {
    $MQL_SHELL "$1" 2>/dev/null
}

echo "[1/7] Inicializando banco de dados..."
execute_mql "INIT DATABASE $DB_NAME"
echo ""

echo "[2/7] Criando collections..."
execute_mql "USE $DB_NAME; CREATE COLLECTION clientes; CREATE COLLECTION mesas; CREATE COLLECTION categorias; CREATE COLLECTION produtos; CREATE COLLECTION pedidos; CREATE COLLECTION itens_pedido"
echo ""

echo "[3/7] Inserindo categorias..."
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 1, nome: 'Entradas'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 2, nome: 'Pratos Principais'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 3, nome: 'Bebidas'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 4, nome: 'Sobremesas'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 5, nome: 'Lanches'})"
echo ""

echo "[4/7] Inserindo produtos do cardápio..."
# Entradas
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'E001', nome: 'Bruschetta', preco: 18.90, categoria: 'Entradas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'E002', nome: 'Bolinhos de Bacalhau', preco: 24.90, categoria: 'Entradas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'E003', nome: 'Carpaccio', preco: 32.90, categoria: 'Entradas'})"
# Pratos principais
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'P001', nome: 'Filé Mignon', preco: 68.90, categoria: 'Pratos Principais'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'P002', nome: 'Picanha na Brasa', preco: 72.90, categoria: 'Pratos Principais'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'P003', nome: 'Salmão Grelhado', preco: 58.90, categoria: 'Pratos Principais'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'P004', nome: 'Frango à Parmegiana', preco: 45.90, categoria: 'Pratos Principais'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'P005', nome: 'Lasanha à Bolonhesa', preco: 42.90, categoria: 'Pratos Principais'})"
# Bebidas
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'B001', nome: 'Refrigerante Lata', preco: 6.90, categoria: 'Bebidas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'B002', nome: 'Suco Natural', preco: 12.90, categoria: 'Bebidas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'B003', nome: 'Cerveja Artesanal', preco: 18.90, categoria: 'Bebidas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'B004', nome: 'Vinho Tinto', preco: 45.90, categoria: 'Bebidas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'B005', nome: 'Água Mineral', preco: 5.90, categoria: 'Bebidas'})"
# Sobremesas
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'S001', nome: 'Pudim de Leite', preco: 15.90, categoria: 'Sobremesas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'S002', nome: 'Torta Alemã', preco: 18.90, categoria: 'Sobremesas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'S003', nome: 'Sorvete', preco: 14.90, categoria: 'Sobremesas'})"
# Lanches
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'L001', nome: 'Hambúrguer Artesanal', preco: 32.90, categoria: 'Lanches'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'L002', nome: 'Cheeseburger', preco: 28.90, categoria: 'Lanches'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({codigo: 'L003', nome: 'Hot Dog', preco: 18.90, categoria: 'Lanches'})"
echo ""

echo "[5/7] Configurando mesas..."
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 1, capacidade: 4, status: 'livre'})"
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 2, capacidade: 4, status: 'livre'})"
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 3, capacidade: 6, status: 'livre'})"
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 4, capacidade: 2, status: 'livre'})"
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 5, capacidade: 8, status: 'livre'})"
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 6, capacidade: 4, status: 'ocupada'})"
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 7, capacidade: 2, status: 'reservada'})"
execute_mql "USE $DB_NAME; INSERT INTO mesas ({numero: 8, capacidade: 6, status: 'livre'})"
echo ""

echo "[6/7] Cadastrando clientes..."
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '11122233344', nome: 'Carlos Silva', telefone: '11988887777', fidelidade: 'ouro'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '22233344455', nome: 'Mariana Oliveira', telefone: '11988887778', fidelidade: 'prata'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '33344455566', nome: 'Roberto Santos', telefone: '11988887779', fidelidade: 'bronze'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '44455566677', nome: 'Juliana Costa', telefone: '11988887770', fidelidade: 'ouro'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '55566677788', nome: 'Paulo Almeida', telefone: '11988887771', fidelidade: 'prata'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '66677788899', nome: 'Fernanda Lima', telefone: '11988887772', fidelidade: 'ouro'})"
echo ""

echo "[7/7] Registrando pedidos..."
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1001, mesa: 1, cliente: '11122233344', data: '2024-03-15', status: 'finalizado', valor_total: 156.70})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1002, mesa: 3, cliente: '22233344455', data: '2024-03-15', status: 'em_preparacao', valor_total: 234.60})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1003, mesa: 6, cliente: '33344455566', data: '2024-03-15', status: 'aberto', valor_total: 85.50})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1004, mesa: 4, cliente: '44455566677', data: '2024-03-14', status: 'finalizado', valor_total: 189.90})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1005, mesa: 5, cliente: '55566677788', data: '2024-03-14', status: 'finalizado', valor_total: 312.50})"
echo ""

echo "=========================================="
echo "  CONSULTAS DO SISTEMA"
echo "=========================================="
echo ""

echo "=== CARDÁPIO ==="
$MQL_SHELL "USE $DB_NAME; FIND produtos"
echo ""

echo "=== MESAS ==="
$MQL_SHELL "USE $DB_NAME; FIND mesas"
echo ""

echo "=== CLIENTES ==="
$MQL_SHELL "USE $DB_NAME; FIND clientes"
echo ""

echo "=== PEDIDOS ==="
$MQL_SHELL "USE $DB_NAME; FIND pedidos"
echo ""

echo "=========================================="
echo "  RESTAURANTE CONFIGURADO!"
echo "=========================================="
echo ""
echo "Consultas úteis:"
echo "  - Ver mesas livres: USE $DB_NAME; FIND mesas WHERE status = 'livre'"
echo "  - Clientes Ouro: USE $DB_NAME; FIND clientes WHERE fidelidade = 'ouro'"
echo "  - Pedidos abertos: USE $DB_NAME; FIND pedidos WHERE status = 'aberto'"
echo "  - Pratos principais: USE $DB_NAME; FIND produtos WHERE categoria = 'Pratos Principais'"
echo ""
