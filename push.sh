#!/bin/bash
# JARGO: Auto-Push CI/CD Pipeline (SSH Optimized)

MSG=$1
if [ -z "$MSG" ]; then
    echo "🔥 ERROR: Pesan commit tidak boleh kosong."
    echo "Eksekusi: ./push.sh \"feat(ai): inisialisasi arsitektur neural dns\""
    exit 1
fi

# Injeksi repositori jika belum terhubung
if [ ! -d ".git" ]; then
    git init
    git branch -M main
    # Mengikat ke repo organisasi via SSH sesuai instruksi absolut
    git remote add origin git@github.com:contacindogaronet-ops/indogaro-ai.git
fi

git add .
git commit -m "$MSG"
git push -u origin main
