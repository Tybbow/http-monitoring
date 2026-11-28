Commande intéressante : 

docker compose exec -T db psql -U monitoring -qc "delete from domains"; echo cleaned
