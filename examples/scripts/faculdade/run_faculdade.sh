#!/bin/bash

# ============================================
# Script de Automação - Sistema de Faculdade
# ============================================

# Detectar diretório do script e raiz do projeto
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../../" && pwd)"
MQL_SHELL="$PROJECT_ROOT/shell"
DB_NAME="faculdade"

echo "=========================================="
echo "  SISTEMA DE GERENCIAMENTO DE FACULDADE"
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
execute_mql "USE $DB_NAME; CREATE COLLECTION cursos; CREATE COLLECTION disciplinas; CREATE COLLECTION alunos; CREATE COLLECTION matriculas"
echo ""

echo "[3/7] Inserindo cursos..."
execute_mql "USE $DB_NAME; INSERT INTO cursos ({codigo: 'CC', nome: 'Ciência da Computação', duracao: 8, turno: 'Matutino'})"
execute_mql "USE $DB_NAME; INSERT INTO cursos ({codigo: 'EC', nome: 'Engenharia Civil', duracao: 10, turno: 'Integral'})"
execute_mql "USE $DB_NAME; INSERT INTO cursos ({codigo: 'AD', nome: 'Administração', duracao: 8, turno: 'Noturno'})"
execute_mql "USE $DB_NAME; INSERT INTO cursos ({codigo: 'RH', nome: 'Recursos Humanos', duracao: 6, turno: 'Noturno'})"
execute_mql "USE $DB_NAME; INSERT INTO cursos ({codigo: 'ME', nome: 'Medicina', duracao: 12, turno: 'Integral'})"
echo ""

echo "[4/7] Inserindo disciplinas..."
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'CC001', nome: 'Introdução à Programação', creditos: 4, semestre: 1})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'CC002', nome: 'Estrutura de Dados', creditos: 4, semestre: 2})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'CC003', nome: 'Banco de Dados', creditos: 4, semestre: 3})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'CC004', nome: 'Algoritmos', creditos: 4, semestre: 2})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'EC001', nome: 'Cálculo I', creditos: 4, semestre: 1})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'EC002', nome: 'Física I', creditos: 4, semestre: 1})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'AD001', nome: 'Introdução à Administração', creditos: 4, semestre: 1})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'RH001', nome: 'Psicologia Organizacional', creditos: 4, semestre: 1})"
echo ""

echo "[5/7] Inserindo alunos..."
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024001', nome: 'João Silva Santos', cpf: '12345678901', email: 'joao.silva@email.com', telefone: '11999990001', curso: 'CC', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024002', nome: 'Maria Oliveira Souza', cpf: '23456789012', email: 'maria.oliveira@email.com', telefone: '11999990002', curso: 'CC', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024003', nome: 'Pedro Costa Lima', cpf: '34567890123', email: 'pedro.costa@email.com', telefone: '11999990003', curso: 'EC', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024004', nome: 'Ana Paula Rodrigues', cpf: '45678901234', email: 'ana.rodrigues@email.com', telefone: '11999990004', curso: 'AD', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024005', nome: 'Carlos Eduardo Ferreira', cpf: '56789012345', email: 'carlos.ferreira@email.com', telefone: '11999990005', curso: 'CC', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024006', nome: 'Juliana Martins', cpf: '67890123456', email: 'juliana.martins@email.com', telefone: '11999990006', curso: 'RH', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024007', nome: 'Ricardo Almeida', cpf: '78901234567', email: 'ricardo.almeida@email.com', telefone: '11999990007', curso: 'ME', status: 'ativo'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({matricula: '2024008', nome: 'Fernanda Souza', cpf: '89012345678', email: 'fernanda.souza@email.com', telefone: '11999990008', curso: 'CC', status: 'trancado'})"
echo ""

echo "[6/7] Inserindo matrículas..."
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024001', disciplina: 'CC001', ano: 2024, semestre: 1, nota1: 8.5, nota2: 9.0, nota3: 8.0, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024001', disciplina: 'CC002', ano: 2024, semestre: 1, nota1: 7.0, nota2: 8.0, nota3: 7.5, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024002', disciplina: 'CC001', ano: 2024, semestre: 1, nota1: 9.0, nota2: 9.5, nota3: 10.0, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024002', disciplina: 'CC002', ano: 2024, semestre: 1, nota1: 8.0, nota2: 8.5, nota3: 9.0, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024003', disciplina: 'EC001', ano: 2024, semestre: 1, nota1: 6.0, nota2: 7.0, nota3: 6.5, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024003', disciplina: 'EC002', ano: 2024, semestre: 1, nota1: 5.5, nota2: 6.0, nota3: 5.0, situacao: 'reprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024004', disciplina: 'AD001', ano: 2024, semestre: 1, nota1: 8.0, nota2: 8.0, nota3: 8.5, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024005', disciplina: 'CC001', ano: 2024, semestre: 1, nota1: 7.5, nota2: 8.0, nota3: 7.0, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024005', disciplina: 'CC003', ano: 2024, semestre: 1, nota1: 9.0, nota2: 9.0, nota3: 9.5, situacao: 'aprovado'})"
execute_mql "USE $DB_NAME; INSERT INTO matriculas ({aluno: '2024006', disciplina: 'RH001', ano: 2024, semestre: 1, nota1: 8.5, nota2: 9.0, nota3: 8.0, situacao: 'aprovado'})"
echo ""

echo "[7/7] Consultando dados..."
echo ""
echo "=== CURSOS ==="
$MQL_SHELL "USE $DB_NAME; FIND cursos"
echo ""

echo "=== DISCIPLINAS ==="
$MQL_SHELL "USE $DB_NAME; FIND disciplinas"
echo ""

echo "=== ALUNOS ==="
$MQL_SHELL "USE $DB_NAME; FIND alunos"
echo ""

echo "=== MATRÍCULAS ==="
$MQL_SHELL "USE $DB_NAME; FIND matriculas"
echo ""

echo "=========================================="
echo "  SISTEMA DE FACULDADE CONFIGURADO!"
echo "=========================================="
echo ""
echo "Consultas úteis:"
echo "  - Alunos do curso de CC: USE $DB_NAME; FIND alunos WHERE curso = 'CC'"
echo "  - Alunos ativos: USE $DB_NAME; FIND alunos WHERE status = 'ativo'"
echo "  - Matrículas aprovadas: USE $DB_NAME; FIND matriculas WHERE situacao = 'aprovado'"
echo ""
