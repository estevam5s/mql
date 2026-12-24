#!/bin/bash

# ============================================
# Script de Automação - Sistema de Notas
# ============================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../../" && pwd)"
MQL_SHELL="$PROJECT_ROOT/shell"
DB_NAME="notas"

echo "=========================================="
echo "  SISTEMA DE CADASTRO DE NOTAS"
echo "=========================================="
echo ""

# Função para executar comandos MQL
execute_mql() {
    $MQL_SHELL "$1" 2>/dev/null
}

echo "[1/6] Inicializando banco de dados..."
execute_mql "INIT DATABASE $DB_NAME"
echo ""

echo "[2/6] Criando collections..."
execute_mql "USE $DB_NAME; CREATE COLLECTION alunos; CREATE COLLECTION disciplinas; CREATE COLLECTION bimestres; CREATE COLLECTION notas; CREATE COLLECTION medias"
echo ""

echo "[3/6] Cadastrando alunos..."
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R001', nome: 'Ana Beatriz Silva', serie: 1, turma: 'A'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R002', nome: 'Bruno Costa Santos', serie: 1, turma: 'A'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R003', nome: 'Carla Oliveira Lima', serie: 2, turma: 'B'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R004', nome: 'Daniel Ferreira Rocha', serie: 2, turma: 'B'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R005', nome: 'Eduarda Almeida Pinto', serie: 3, turma: 'A'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R006', nome: 'Felipe Sousa Castro', serie: 3, turma: 'A'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R007', nome: 'Gabriela Nunes Vieira', serie: 1, turma: 'B'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R008', nome: 'Henrique Martins Dias', serie: 2, turma: 'A'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R009', nome: 'Isabella Rodrigues Lima', serie: 3, turma: 'B'})"
execute_mql "USE $DB_NAME; INSERT INTO alunos ({ra: 'R010', nome: 'João Pedro Teixeira', serie: 2, turma: 'A'})"
echo ""

echo "[4/6] Cadastrando disciplinas..."
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'MAT', nome: 'Matemática', professor: 'Prof. Carlos'})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'PORT', nome: 'Português', professor: 'Profa. Ana'})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'CIEN', nome: 'Ciências', professor: 'Prof. Roberto'})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'HIST', nome: 'História', professor: 'Profa. Julia'})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'GEO', nome: 'Geografia', professor: 'Prof. Marcos'})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'ING', nome: 'Inglês', professor: 'Profa. Paula'})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'ED_FIS', nome: 'Educação Física', professor: 'Prof. Fernando'})"
execute_mql "USE $DB_NAME; INSERT INTO disciplinas ({codigo: 'ART', nome: 'Arte', professor: 'Profa. Carla'})"
echo ""

echo "[5/6] Registrando bimestres..."
execute_mql "USE $DB_NAME; INSERT INTO bimestres ({id: 1, nome: '1º Bimestre'})"
execute_mql "USE $DB_NAME; INSERT INTO bimestres ({id: 2, nome: '2º Bimestre'})"
execute_mql "USE $DB_NAME; INSERT INTO bimestres ({id: 3, nome: '3º Bimestre'})"
execute_mql "USE $DB_NAME; INSERT INTO bimestres ({id: 4, nome: '4º Bimestre'})"
echo ""

echo "[6/6] Lançando notas..."
# 1º Bimestre
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R001', disciplina: 'MAT', bimestre: 1, prova1: 8.5, prova2: 9.0, trabalho: 8.0, media: 8.5})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R001', disciplina: 'PORT', bimestre: 1, prova1: 7.0, prova2: 8.5, trabalho: 9.0, media: 8.2})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R001', disciplina: 'CIEN', bimestre: 1, prova1: 9.0, prova2: 9.5, trabalho: 10.0, media: 9.5})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R002', disciplina: 'MAT', bimestre: 1, prova1: 6.0, prova2: 7.0, trabalho: 7.5, media: 6.8})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R002', disciplina: 'PORT', bimestre: 1, prova1: 8.0, prova2: 8.5, trabalho: 9.0, media: 8.5})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R002', disciplina: 'CIEN', bimestre: 1, prova1: 7.5, prova2: 8.0, trabalho: 8.0, media: 7.8})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R003', disciplina: 'MAT', bimestre: 1, prova1: 9.0, prova2: 9.5, trabalho: 10.0, media: 9.5})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R003', disciplina: 'PORT', bimestre: 1, prova1: 8.5, prova2: 9.0, trabalho: 8.0, media: 8.5})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R004', disciplina: 'MAT', bimestre: 1, prova1: 5.0, prova2: 6.0, trabalho: 6.5, media: 5.8})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R004', disciplina: 'PORT', bimestre: 1, prova1: 6.5, prova2: 7.0, trabalho: 7.0, media: 6.8})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R004', disciplina: 'ING', bimestre: 1, prova1: 8.0, prova2: 8.5, trabalho: 9.0, media: 8.5})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R005', disciplina: 'MAT', bimestre: 1, prova1: 10.0, prova2: 9.5, trabalho: 10.0, media: 9.8})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R005', disciplina: 'PORT', bimestre: 1, prova1: 9.0, prova2: 9.5, trabalho: 9.0, media: 9.2})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R005', disciplina: 'CIEN', bimestre: 1, prova1: 8.5, prova2: 9.0, trabalho: 9.5, media: 9.0})"

# 2º Bimestre
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R001', disciplina: 'MAT', bimestre: 2, prova1: 9.0, prova2: 8.5, trabalho: 9.0, media: 8.8})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R001', disciplina: 'PORT', bimestre: 2, prova1: 8.0, prova2: 8.0, trabalho: 8.5, media: 8.2})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R001', disciplina: 'CIEN', bimestre: 2, prova1: 8.5, prova2: 9.0, trabalho: 9.5, media: 9.0})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R002', disciplina: 'MAT', bimestre: 2, prova1: 7.0, prova2: 7.5, trabalho: 8.0, media: 7.5})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R002', disciplina: 'PORT', bimestre: 2, prova1: 9.0, prova2: 9.5, trabalho: 10.0, media: 9.5})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R003', disciplina: 'MAT', bimestre: 2, prova1: 8.5, prova2: 9.0, trabalho: 9.5, media: 9.0})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R003', disciplina: 'PORT', bimestre: 2, prova1: 9.0, prova2: 9.5, trabalho: 9.0, media: 9.2})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R004', disciplina: 'MAT', bimestre: 2, prova1: 6.0, prova2: 6.5, trabalho: 7.0, media: 6.5})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R004', disciplina: 'PORT', bimestre: 2, prova1: 7.0, prova2: 7.5, trabalho: 8.0, media: 7.5})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R004', disciplina: 'ING', bimestre: 2, prova1: 8.5, prova2: 9.0, trabalho: 9.5, media: 9.0})"

execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R005', disciplina: 'MAT', bimestre: 2, prova1: 9.5, prova2: 10.0, trabalho: 10.0, media: 9.8})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R005', disciplina: 'PORT', bimestre: 2, prova1: 9.5, prova2: 9.0, trabalho: 9.5, media: 9.3})"
execute_mql "USE $DB_NAME; INSERT INTO notas ({aluno: 'R005', disciplina: 'CIEN', bimestre: 2, prova1: 9.0, prova2: 9.5, trabalho: 10.0, media: 9.5})"

echo ""
echo "=========================================="
echo "  CONSULTAS DO SISTEMA"
echo "=========================================="
echo ""

echo "=== ALUNOS ==="
$MQL_SHELL "USE $DB_NAME; FIND alunos"
echo ""

echo "=== DISCIPLINAS ==="
$MQL_SHELL "USE $DB_NAME; FIND disciplinas"
echo ""

echo "=== NOTAS ==="
$MQL_SHELL "USE $DB_NAME; FIND notas"
echo ""

echo "=========================================="
echo "  SISTEMA DE NOTAS CONFIGURADO!"
echo "=========================================="
echo ""
echo "Consultas úteis:"
echo "  - Ver notas de Matemática: USE $DB_NAME; FIND notas WHERE disciplina = 'MAT'"
echo "  - Ver alunos da 1ª série: USE $DB_NAME; FIND alunos WHERE serie = 1"
echo "  - Ver 1º bimestre: USE $DB_NAME; FIND notas WHERE bimestre = 1"
echo "  - Alunos com média > 8: USE $DB_NAME; FIND notas WHERE media > 8"
echo ""
