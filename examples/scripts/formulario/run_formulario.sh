#!/bin/bash

# ============================================
# Script de Automação - Sistema de Formulários
# ============================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../../" && pwd)"
MQL_SHELL="$PROJECT_ROOT/shell"
DB_NAME="formulario"

echo "=========================================="
echo "  SISTEMA DE FORMULÁRIOS"
echo "=========================================="
echo ""

# Função para executar comandos MQL
execute_mql() {
    $MQL_SHELL "$1" 2>/dev/null
}

echo "[1/5] Inicializando banco de dados..."
execute_mql "INIT DATABASE $DB_NAME"
echo ""

echo "[2/5] Criando collections..."
execute_mql "USE $DB_NAME; CREATE COLLECTION formularios; CREATE COLLECTION perguntas; CREATE COLLECTION respostas; CREATE COLLECTION usuarios"
echo ""

echo "[3/5] Criando formulários..."
execute_mql "USE $DB_NAME; INSERT INTO formularios ({id: 1, titulo: 'Pesquisa de Satisfação', descricao: 'Avaliação dos serviços', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO formularios ({id: 2, titulo: 'Cadastro de Cliente', descricao: 'Formulário de cadastro', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO formularios ({id: 3, titulo: 'Avaliação de Produto', descricao: 'Pesquisa sobre produto', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO formularios ({id: 4, titulo: 'Inscrição Evento', descricao: 'Formulário de inscrição', status: 'encerrado'})"
execute_mql "USE $DB_NAME; INSERT INTO formularios ({id: 5, titulo: 'Sugestões e Reclamações', descricao: 'Canal de atendimento', status: 'ativo'})"
echo ""

echo "[4/5] Criando perguntas..."
# Pesquisa Satisfação
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 1, id: 1, texto: 'Qual é a sua idade?', tipo: 'numero', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 1, id: 2, texto: 'Gênero', tipo: 'opcao', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 1, id: 3, texto: 'Como você avalia nosso atendimento?', tipo: 'escala', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 1, id: 4, texto: 'Você recomendaria?', tipo: 'opcao', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 1, id: 5, texto: 'Comentário', tipo: 'texto', obrigatoria: false})"

# Cadastro Cliente
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 1, texto: 'Nome completo', tipo: 'texto', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 2, texto: 'CPF', tipo: 'texto', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 3, texto: 'E-mail', tipo: 'email', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 4, texto: 'Telefone', tipo: 'telefone', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 5, texto: 'Endereço', tipo: 'texto', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 6, texto: 'Cidade', tipo: 'texto', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 7, texto: 'Estado', tipo: 'opcao', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 2, id: 8, texto: 'Data de nascimento', tipo: 'data', obrigatoria: true})"

# Avaliação Produto
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 3, id: 1, texto: 'Qual produto?', tipo: 'texto', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 3, id: 2, texto: 'Nota qualidade', tipo: 'escala', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 3, id: 3, texto: 'Atendeu expectativas?', tipo: 'opcao', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 3, id: 4, texto: 'Comentários', tipo: 'texto', obrigatoria: false})"

# Sugestões
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 5, id: 1, texto: 'Seu nome', tipo: 'texto', obrigatoria: false})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 5, id: 2, texto: 'Seu e-mail', tipo: 'email', obrigatoria: false})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 5, id: 3, texto: 'Tipo', tipo: 'opcao', obrigatoria: true})"
execute_mql "USE $DB_NAME; INSERT INTO perguntas ({formulario: 5, id: 4, texto: 'Descrição', tipo: 'texto', obrigatoria: true})"
echo ""

echo "[5/5] Registrando usuários e respostas..."
execute_mql "USE $DB_NAME; INSERT INTO usuarios ({id: 1, nome: 'João Silva', email: 'joao@email.com'})"
execute_mql "USE $DB_NAME; INSERT INTO usuarios ({id: 2, nome: 'Maria Oliveira', email: 'maria@email.com'})"
execute_mql "USE $DB_NAME; INSERT INTO usuarios ({id: 3, nome: 'Pedro Santos', email: 'pedro@email.com'})"
execute_mql "USE $DB_NAME; INSERT INTO usuarios ({id: 4, nome: 'Ana Costa', email: 'ana@email.com'})"
execute_mql "USE $DB_NAME; INSERT INTO usuarios ({id: 5, nome: 'Carlos Lima', email: 'carlos@email.com'})"

# Respostas Pesquisa Satisfação
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 1, pergunta: 1, resposta: 35})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 1, pergunta: 2, resposta: 'Masculino'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 1, pergunta: 3, resposta: 5})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 1, pergunta: 4, resposta: 'Sim'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 1, pergunta: 5, resposta: 'Excelente!})"

execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 2, pergunta: 1, resposta: 28})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 2, pergunta: 2, resposta: 'Feminino'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 2, pergunta: 3, resposta: 4})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 1, usuario: 2, pergunta: 4, resposta: 'Sim'})"

# Respostas Cadastro
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 4, pergunta: 1, resposta: 'Ana Costa'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 4, pergunta: 2, resposta: '12345678900'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 4, pergunta: 3, resposta: 'ana@email.com'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 4, pergunta: 4, resposta: '11988887777'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 4, pergunta: 5, resposta: 'Av. Paulista, 100'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 4, pergunta: 6, resposta: 'São Paulo'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 4, pergunta: 7, resposta: 'SP'})"

execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 5, pergunta: 1, resposta: 'Carlos Lima'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 5, pergunta: 2, resposta: '98765432100'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 5, pergunta: 3, resposta: 'carlos@email.com'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 5, pergunta: 4, resposta: '11977778888'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 2, usuario: 5, pergunta: 5, resposta: 'Rua Augusta, 500'})"

# Respostas Avaliação
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 3, usuario: 1, pergunta: 1, resposta: 'Smartphone X'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 3, usuario: 1, pergunta: 2, resposta: 9})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 3, usuario: 1, pergunta: 3, resposta: 'Superou'})"

execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 3, usuario: 2, pergunta: 1, resposta: 'Notebook Pro'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 3, usuario: 2, pergunta: 2, resposta: 7})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 3, usuario: 2, pergunta: 3, resposta: 'Atendeu'})"

# Respostas Sugestões
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 5, usuario: 3, pergunta: 1, resposta: 'Pedro Santos'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 5, usuario: 3, pergunta: 2, resposta: 'pedro@email.com'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 5, usuario: 3, pergunta: 3, resposta: 'Sugestão'})"
execute_mql "USE $DB_NAME; INSERT INTO respostas ({formulario: 5, usuario: 3, pergunta: 4, resposta: 'Adicionar mais opções de pagamento'})"
echo ""

echo "=========================================="
echo "  CONSULTAS DO SISTEMA"
echo "=========================================="
echo ""

echo "=== FORMULÁRIOS ==="
$MQL_SHELL "USE $DB_NAME; FIND formularios"
echo ""

echo "=== PERGUNTAS ==="
$MQL_SHELL "USE $DB_NAME; FIND perguntas"
echo ""

echo "=== USUÁRIOS ==="
$MQL_SHELL "USE $DB_NAME; FIND usuarios"
echo ""

echo "=== RESPOSTAS ==="
$MQL_SHELL "USE $DB_NAME; FIND respostas"
echo ""

echo "=========================================="
echo "  FORMULÁRIOS CONFIGURADOS!"
echo "=========================================="
echo ""
echo "Consultas úteis:"
echo "  - Ver formulários ativos: USE $DB_NAME; FIND formularios WHERE status = 'ativo'"
echo "  - Ver perguntas de um formulário: USE $DB_NAME; FIND perguntas WHERE formulario = 1"
echo "  - Ver respostas de um formulário: USE $DB_NAME; FIND respostas WHERE formulario = 1"
echo ""
