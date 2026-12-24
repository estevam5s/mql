#!/bin/bash

# ============================================
# Script de Automação - Sistema de Cafeteria
# ============================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../../" && pwd)"
MQL_SHELL="$PROJECT_ROOT/shell"
DB_NAME="cafeteria"

echo "=========================================="
echo "  SISTEMA DE GESTÃO DE CAFETERIA"
echo "=========================================="
echo ""

# Função para executar comandos MQL
execute_mql() {
    $MQL_SHELL "$1" 2>/dev/null
}

echo "[1/8] Inicializando banco de dados..."
execute_mql "INIT DATABASE $DB_NAME"
echo ""

echo "[2/8] Criando collections..."
execute_mql "USE $DB_NAME; CREATE COLLECTION categorias; CREATE COLLECTION fornecedores; CREATE COLLECTION produtos; CREATE COLLECTION clientes; CREATE COLLECTION pedidos; CREATE COLLECTION itens_pedido; CREATE COLLECTION funcionarios; CREATE COLLECTION mesas; CREATE COLLECTION caixa; CREATE COLLECTION estoque; CREATE COLLECTION relatorios"
echo ""

echo "[3/8] Inserindo categorias..."
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 1, nome: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 2, nome: 'Chás'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 3, nome: 'Bebidas Geladas'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 4, nome: 'Lanches'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 5, nome: 'Doces'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 6, nome: 'Padaria'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 7, nome: 'Café em Grãos'})"
execute_mql "USE $DB_NAME; INSERT INTO categorias ({id: 8, nome: 'Acessórios'})"
echo ""

echo "[4/8] Cadastrando fornecedores..."
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '11111111000111', nome_fantasia: 'Café Brasil', categoria: 'café'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '22222222000222', nome_fantasia: 'Padaria Artesanal', categoria: 'padaria'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '33333333000333', nome_fantasia: 'Laticínios Vale', categoria: 'laticínios'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '44444444000444', nome_fantasia: 'Bebidas Rápido', categoria: 'bebidas'})"
execute_mql "USE $DB_NAME; INSERT INTO fornecedores ({cnpj: '55555555000555', nome_fantasia: 'Casa do Açougue', categoria: 'carnes'})"
echo ""

echo "[5/8] Cadastrando produtos..."
# Cafés
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF001', nome: 'Café Expresso', preco_venda: 6.00, categoria: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF002', nome: 'Café Latte', preco_venda: 12.00, categoria: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF003', nome: 'Cappuccino', preco_venda: 14.00, categoria: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF004', nome: 'Mocha', preco_venda: 16.00, categoria: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF005', nome: 'Macchiato', preco_venda: 9.00, categoria: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF006', nome: 'Affogato', preco_venda: 18.00, categoria: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF007', nome: 'Cold Brew', preco_venda: 14.00, categoria: 'Cafés'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CAF008', nome: 'Flat White', preco_venda: 13.00, categoria: 'Cafés'})"
# Chás
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CHA001', nome: 'Chá Verde', preco_venda: 8.00, categoria: 'Chás'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CHA002', nome: 'Chá Preto', preco_venda: 7.00, categoria: 'Chás'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'CHA003', nome: 'Chá de Frutas', preco_venda: 12.00, categoria: 'Chás'})"
# Bebidas Geladas
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'BG001', nome: 'Refrigerante Lata', preco_venda: 7.00, categoria: 'Bebidas Geladas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'BG002', nome: 'Suco Natural', preco_venda: 12.00, categoria: 'Bebidas Geladas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'BG003', nome: 'Água Mineral', preco_venda: 5.00, categoria: 'Bebidas Geladas'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'BG004', nome: 'Milkshake', preco_venda: 18.00, categoria: 'Bebidas Geladas'})"
# Lanches
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'LAN001', nome: 'Sanduíche Natural', preco_venda: 18.00, categoria: 'Lanches'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'LAN002', nome: 'Baguete', preco_venda: 15.00, categoria: 'Lanches'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'LAN003', nome: 'Croissant', preco_venda: 14.00, categoria: 'Lanches'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'LAN004', nome: 'Pão de Queijo', preco_venda: 6.00, categoria: 'Lanches'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'LAN005', nome: 'Torrada', preco_venda: 10.00, categoria: 'Lanches'})"
# Doces
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'DOC001', nome: 'Bolo de Chocolate', preco_venda: 12.00, categoria: 'Doces'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'DOC002', nome: 'Torta Holandesa', preco_venda: 15.00, categoria: 'Doces'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'DOC003', nome: 'Pudim de Leite', preco_venda: 10.00, categoria: 'Doces'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'DOC004', nome: 'Brigadeiro', preco_venda: 8.00, categoria: 'Doces'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'DOC005', nome: 'Cheesecake', preco_venda: 18.00, categoria: 'Doces'})"
# Padaria
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'PAD001', nome: 'Pão Francês', preco_venda: 3.00, categoria: 'Padaria'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'PAD002', nome: 'Croissant', preco_venda: 8.00, categoria: 'Padaria'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'PAD003', nome: 'Brioche', preco_venda: 12.00, categoria: 'Padaria'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'PAD004', nome: 'Pão Ciabatta', preco_venda: 10.00, categoria: 'Padaria'})"
# Grãos
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'GRA001', nome: 'Café 250g', preco_venda: 35.00, categoria: 'Café em Grãos'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'GRA002', nome: 'Café 500g', preco_venda: 60.00, categoria: 'Café em Grãos'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'GRA003', nome: 'Café Premium 250g', preco_venda: 75.00, categoria: 'Café em Grãos'})"
# Acessórios
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ACE001', nome: 'Caneca Personalizada', preco_venda: 25.00, categoria: 'Acessórios'})"
execute_mql "USE $DB_NAME; INSERT INTO produtos ({sku: 'ACE002', nome: 'Copo de Vidro', preco_venda: 15.00, categoria: 'Acessórios'})"
echo ""

echo "[6/8] Cadastrando clientes..."
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '11122233344', nome: 'João Silva Santos', email: 'joao@email.com', telefone: '11988887777', cidade: 'São Paulo', credito: 500.00, pontos: 150, fidelidade: 'ouro'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '22233344455', nome: 'Maria Oliveira Lima', email: 'maria@email.com', telefone: '11988887778', cidade: 'São Paulo', credito: 300.00, pontos: 80, fidelidade: 'prata'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '33344455566', nome: 'Pedro Costa Almeida', email: 'pedro@email.com', telefone: '11988887779', cidade: 'Campinas', credito: 200.00, pontos: 45, fidelidade: 'bronze'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '44455566677', nome: 'Ana Rodrigues Ferreira', email: 'ana@email.com', telefone: '11988887770', cidade: 'São Paulo', credito: 800.00, pontos: 250, fidelidade: 'ouro'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '55566677788', nome: 'Carlos Eduardo Silva', email: 'carlos@email.com', telefone: '11988887771', cidade: 'São Paulo', credito: 150.00, pontos: 20, fidelidade: 'bronze'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '66677788899', nome: 'Fernanda Lima Santos', email: 'fernanda@email.com', telefone: '11988887772', cidade: 'Rio de Janeiro', credito: 400.00, pontos: 120, fidelidade: 'prata'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '77788899900', nome: 'Roberto Carlos Oliveira', email: 'roberto@email.com', telefone: '11988887773', cidade: 'São Paulo', credito: 600.00, pontos: 200, fidelidade: 'ouro'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cpf: '88899900011', nome: 'Juliana Aparecida Costa', email: 'juliana@email.com', telefone: '11988887774', cidade: 'Santo André', credito: 250.00, pontos: 60, fidelidade: 'prata'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cnpj: '12345678000100', nome_fantasia: 'Tech Solutions', email: 'tech@empresa.com', telefone: '1133339999', cidade: 'São Paulo', limite: 5000.00, tipo: 'pj'})"
execute_mql "USE $DB_NAME; INSERT INTO clientes ({cnpj: '23456789000111', nome_fantasia: 'Instituto Educação', email: 'instituto@edu.com', telefone: '1133338888', cidade: 'São Paulo', limite: 3000.00, tipo: 'pj'})"
echo ""

echo "[7/8] Cadastrando funcionários..."
execute_mql "USE $DB_NAME; INSERT INTO funcionarios ({cpf: '11111111111', nome: 'Carlos Alberto Santos', cargo: 'Gerente', salario: 4500.00})"
execute_mql "USE $DB_NAME; INSERT INTO funcionarios ({cpf: '22222222222', nome: 'Mariana Oliveira Costa', cargo: 'Barista', salario: 2200.00})"
execute_mql "USE $DB_NAME; INSERT INTO funcionarios ({cpf: '33333333333', nome: 'Roberto Lima Silva', cargo: 'Barista', salario: 2200.00})"
execute_mql "USE $DB_NAME; INSERT INTO funcionarios ({cpf: '44444444444', nome: 'Fernanda Souza Santos', cargo: 'Atendente', salario: 1800.00})"
execute_mql "USE $DB_NAME; INSERT INTO funcionarios ({cpf: '55555555555', nome: 'Pedro Henrique Oliveira', cargo: 'Cozinheiro', salario: 2500.00})"
execute_mql "USE $DB_NAME; INSERT INTO funcionarios ({cpf: '66666666666', nome: 'Ana Paula Rodrigues', cargo: 'Caixa', salario: 1900.00})"
execute_mql "USE $DB_NAME; INSERT INTO funcionarios ({cpf: '77777777777', nome: 'Juliano Martins Costa', cargo: 'Estoquista', salario: 1700.00})"
echo ""

echo "[8/8] Registrando pedidos..."
# Pedido 1
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1001, data: '2024-03-15', hora: '08:30', mesa: 1, cliente: '11122233344', tipo: 'presencial', status: 'concluido', forma_pagamento: 'pix', valor_total: 32.00})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1002, data: '2024-03-15', hora: '09:15', mesa: 3, cliente: '22233344455', tipo: 'presencial', status: 'concluido', forma_pagamento: 'cartao_credito', valor_total: 25.00})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1003, data: '2024-03-15', hora: '10:00', mesa: null, cliente: '44455566677', tipo: 'delivery', status: 'concluido', forma_pagamento: 'cartao_debito', valor_total: 53.00})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1004, data: '2024-03-15', hora: '11:30', mesa: null, cliente: '12345678000100', tipo: 'corporativo', status: 'concluido', forma_pagamento: 'boleto', valor_total: 300.00})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1005, data: '2024-03-15', hora: '14:00', mesa: 5, cliente: '55566677788', tipo: 'presencial', status: 'concluido', forma_pagamento: 'pix', valor_total: 45.00})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1006, data: '2024-03-15', hora: '15:30', mesa: null, cliente: '66677788899', tipo: 'delivery', status: 'concluido', forma_pagamento: 'pix', valor_total: 22.00})"
execute_mql "USE $DB_NAME; INSERT INTO pedidos ({id: 1007, data: '2024-03-15', hora: '16:00', mesa: 4, cliente: '77788899900', tipo: 'presencial', status: 'aberto', valor_total: 0})"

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

echo "=== FUNCIONÁRIOS ==="
$MQL_SHELL "USE $DB_NAME; FIND funcionarios"
echo ""

echo "=== PEDIDOS ==="
$MQL_SHELL "USE $DB_NAME; FIND pedidos"
echo ""

echo "=========================================="
echo "  CAFETERIA CONFIGURADA!"
echo "=========================================="
echo ""
echo "Consultas úteis:"
echo "  - Ver cafés: USE $DB_NAME; FIND produtos WHERE categoria = 'Cafés'"
echo "  - Clientes Ouro: USE $DB_NAME; FIND clientes WHERE fidelidade = 'ouro'"
echo "  - Pedidos concluídos: USE $DB_NAME; FIND pedidos WHERE status = 'concluido'"
echo "  - Pedidos abertos: USE $DB_NAME; FIND pedidos WHERE status = 'aberto'"
echo "  - Vendas por tipo: USE $DB_NAME; FIND pedidos WHERE tipo = 'delivery'"
echo ""
