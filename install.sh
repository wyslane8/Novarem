#!/bin/bash
set -e

if [ ! -f variables.env ]; then
  cp variables.env.example variables.env
  echo "variables.env créé : renseignez JWT_SECRET, STRIPE_SECRET et URL_FRONT, puis relancez ce script."
  exit 1
fi

mkdir -p data factures
docker compose up -d --build
echo "UpcycleConnect est démarré."
