#!/bin/bash

# ============================================
# Script de Automação - Sistema de Loja
# ============================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../../" && pwd)"
MQL_SHELL="$PROJECT_ROOT/shell"
DB_NAME="loja"

echo "=========================================="
echo "  SISTEMA DE CADASTRO DE LOJA"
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
execute_mql "USE $DB_NAME; CREATE COLLECTION categorias; CREATE COLLECTION fornecedores; CREATE COLLECTION produtos; CREATE COLLECTION clientes; CREATE COLLECTION vendas; CREATE COLLECTION itens_venda; CREATE COLLECTION vendedores"
echo ""

echo "[3/7] Inserindo categorias..."
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 1, nome: 'Eletrônicos', taxa: 0.15})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 2, nome: 'Roupas', taxa: 0.20})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 3, nome: 'Calçados', taxa: 0.20})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 4, nome: 'Acessórios', taxa: 0.18})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 5, nome: 'Moveis', taxa: 0.12})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 6, nome: 'Esportes', taxa: 0.15})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 7, nome: 'Livros', taxa: 0.10})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 8, nome: 'Bebês', taxa: 0.12})"
echo ""

echo "[4/7] Cadastrando fornecedores..."
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '11111111000111', nome_fantasia: 'Tech Distribuidora', telefone: '1133334444', contato: 'Carlos Silva'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '22222222000222', nome_fantasia: 'Moda Fashion', telefone: '1133335555', contato: 'Mariana Oliveira'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '33333333000333', nome_fantasia: 'Casa & Lar', telefone: '1133336666', contato: 'Roberto Lima'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '44444444000444', nome_fantasia: 'Esportes Brasil', telefone: '1133337777', contato: 'Ana Santos'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '55555555000555', nome_fantasia: 'Livraria Cultura', telefone: '1133338888', contato: 'Paulo Costa'})"
echo ""

echo "[5/7] Cadastrando produtos..."
# Eletrônicos
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ELEC001', nome: 'Smartphone Samsung Galaxy S24', preco_venda: 3999.00, estoque: 50, categoria: 'Eletrônicos'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ELEC002', nome: 'Notebook Dell Inspiron 15', preco_venda: 4999.00, estoque: 25, categoria: 'Eletrônicos'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ELEC003', nome: 'Fone de Ouvido Sony', preco_venda: 2799.00, estoque: 40, categoria: 'Eletrônicos'})"
# Roupas
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ROUP001', nome: 'Camiseta Algodão', preco_venda: 49.90, estoque: 200, categoria: 'Roupas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ROUP002', nome: 'Calça Jeans Slim', preco_venda: 159.90, estoque: 100, categoria: 'Roupas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ROUP003', nome: 'Jaqueta de Couro', preco_venda: 299.90, estoque: 30, categoria: 'Roupas'})"
# Calçados
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CALC001', nome: 'Tênis Nike Air Max', preco_venda: 499.90, estoque: 60, categoria: 'Calçados'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CALC002', nome: 'Sandália Havaianas', preco_venda: 39.90, estoque: 300, categoria: 'Calçados'})"
# Móveis
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'MOVE001', nome: 'Sofá 3 Lugares', preco_venda: 2199.00, estoque: 15, categoria: 'Moveis'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'MOVE002', nome: 'Mesa de Jantar', preco_venda: 1599.00, estoque: 10, categoria: 'Moveis'})"
# Esportes
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ESP001', nome: 'Bola de Futebol', preco_venda: 99.90, estoque: 80, categoria: 'Esportes'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ESP002', nome: 'Raquete Tennis', preco_venda: 349.90, estoque: 25, categoria: 'Esportes'})"
# Livros
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'LIV001', nome: 'Guia do Programador', preco_venda: 89.90, estoque: 100, categoria: 'Livros'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'LIV002', nome: 'Clean Code', preco_venda: 109.90, estoque: 75, categoria: 'Livros'})"
# Bebês
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'BEB001', nome: 'Fraldas Pampers', preco_venda: 99.90, estoque: 120, categoria: 'Bebês'})"
echo ""

echo "[6/7] Cadastrando clientes..."
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '11122233344', nome: 'João Silva Santos', email: 'joao.silva@email.com', telefone: '11988887777', limite_credito: 5000.00, tipo: 'pessoa_fisica'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '22233344455', nome: 'Maria Oliveira Lima', email: 'maria.oliveira@email.com', telefone: '11988887778', limite_credito: 3000.00, tipo: 'pessoa_fisica'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '33344455566', nome: 'Pedro Costa Almeida', email: 'pedro.costa@email.com', telefone: '11988887779', limite_credito: 8000.00, tipo: 'pessoa_fisica'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '44455566677', nome: 'Ana Rodrigues Ferreira', email: 'ana.ferreira@email.com', telefone: '11988887770', limite_credito: 4000.00, tipo: 'pessoa_fisica'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cnpj: '12345678000100', nome_fantasia: 'Tech Solutions Ltda', email: 'contato@techsolutions.com.br', telefone: '1133339999', limite_credito: 50000.00, tipo: 'pessoa_juridica'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cnpj: '23456789000111', nome_fantasia: 'Escola Pilot', email: 'compras@pilot.com.br', telefone: '1133338888', limite_credito: 30000.00, tipo: 'pessoa_juridica'})"
echo ""

echo "[7/7] Registrando vendas..."
execute_mql "USE $DB_NAME; INSERT INTO vendas ({id: 1001, data: '2024-03-15', cliente: '11122233344', forma_pagamento: 'pix', status: 'concluida', valor_total: 4198.90})"
execute_mql "USE $DB_NAME; INSERT INTO vendas ({id: 1002, data: '2024-03-15', cliente: '22233344455', forma_pagamento: 'cartao_credito', status: 'concluida', valor_total: 159.90})"
execute_mql "USE $DB_NAME; INSERT INTO vendas ({id: 1003, data: '2024-03-15', cliente: '44455566677', forma_pagamento: 'cartao_debito', status: 'concluida', valor_total: 2348.90})"
execute_mql "USE $DB_NAME; INSERT INTO vendas ({id: 1004, data: '2024-03-15', cliente: '12345678000100', forma_pagamento: 'boleto', status: 'concluida', valor_total: 15999.00})"
execute_mql "USE $DB_NAME; INSERT INTO vendas ({id: 1005, data: '2024-03-16', cliente: '33344455566', forma_pagamento: 'pix', status: 'concluida', valor_total: 89.90})"
execute_mql "USE $DB_NAME; INSERT INTO vendas ({id: 1006, data: '2024-03-16', cliente: '11122233344', forma_pagamento: 'cartao_credito', status: 'concluida', valor_total: 349.90})"
execute_mql "USE $DB_NAME; INSERT INTO vendas ({id: 1007, data: '2024-03-16', cliente: '23456789000111', forma_pagamento: 'boleto', status: 'pendente', valor_total: 9999.00})"
echo ""

echo "=========================================="
echo "  CONSULTAS DO SISTEMA"
echo "=========================================="
echo ""

echo "=== CATEGORIAS ==="
$MQL_SHELL "USE $DB_NAME; FIND categorias"
echo ""

echo "=== FORNECEDORES ==="
$MQL_SHELL "USE $DB_NAME; FIND fornecedores"
echo ""

echo "=== PRODUTOS ==="
$MQL_SHELL "USE $DB_NAME; FIND produtos"
echo ""

echo "=== CLIENTES ==="
$MQL_SHELL "USE $DB_NAME; FIND clientes"
echo ""

echo "=== VENDAS ==="
$MQL_SHELL "USE $DB_NAME; FIND vendas"
echo ""

echo "=========================================="
echo "  LOJA CONFIGURADA!"
echo "=========================================="
echo ""
echo "Consultas úteis:"
echo "  - Ver produtos por categoria: USE $DB_NAME; FIND produtos WHERE categoria = 'Eletrônicos'"
echo "  - Ver clientes ativos: USE $DB_NAME; FIND clientes WHERE ativo = true"
echo "  - Ver vendas concluídas: USE $DB_NAME; FIND vendas WHERE status = 'concluida'"
echo "  - Ver vendas pendentes: USE $DB_NAME; FIND vendas WHERE status = 'pendente'"
echo "  - Ver produtos com estoque baixo: USE $DB_NAME; FIND produtos WHERE estoque < 30"
echo ""
