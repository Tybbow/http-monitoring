# Installation

[Français](#français) · [English](#english)

## Français

Une installation prend cinq minutes. Il faut une machine Linux avec Docker et Docker Compose.

Le [README](README.md) détaille chaque réglage. Ce guide ne garde que l'essentiel.

### 1. Récupérer le code

```sh
git clone https://github.com/Tybbow/ntwrkperf.git
cd ntwrkperf
```

### 2. Créer le fichier de configuration

Cette commande crée le fichier `.env` avec des valeurs aléatoires :

```sh
cat > .env <<EOF
API_KEY=$(openssl rand -hex 24)
ADMIN_PATH=gestion-$(openssl rand -hex 4)
ADMIN_PASSWORD=$(openssl rand -hex 12)
SECRETS_KEY=$(openssl rand -hex 32)
POSTGRES_PASSWORD=$(openssl rand -hex 16)
EOF
cat .env
```

Notez `ADMIN_PATH` et `ADMIN_PASSWORD`, ils servent à entrer dans l'administration. Gardez une copie du fichier `.env` en lieu sûr, car `SECRETS_KEY` est indispensable pour relire les identifiants enregistrés.

`POSTGRES_PASSWORD` est fixé au premier démarrage. Le changer ensuite dans `.env` ne change pas le mot de passe de la base.

### 3. Démarrer

```sh
docker compose up -d --build
```

La première construction prend quelques minutes. Le site répond ensuite sur <http://localhost:3000> (ou sur `http://<adresse-du-serveur>:3000`).

### 4. Ajouter une première URL

Ouvrez `http://localhost:3000/<ADMIN_PATH>`, saisissez `ADMIN_PASSWORD`, puis **Ajouter une URL**. Les premières mesures arrivent dans la minute.

C'est tout pour un usage interne.

### 5. Mettre en ligne (facultatif)

Sur Internet, placez un serveur HTTPS devant le site, pour que le mot de passe ne circule jamais en clair. L'exemple utilise nginx sur Debian ou Ubuntu, avec le nom `monitoring.exemple.com` à remplacer par le vôtre.

**nginx.** Installez-le, puis créez le fichier `/etc/nginx/sites-available/ntwrkperf` :

```sh
sudo apt install nginx
```

```nginx
server {
    listen 80;
    server_name monitoring.exemple.com;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Activez-le et vérifiez la configuration :

```sh
sudo ln -s /etc/nginx/sites-available/ntwrkperf /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
```

**Certificat Let's Encrypt (gratuit).** Le nom doit déjà pointer vers le serveur, et les ports 80 et 443 doivent être ouverts. Certbot obtient le certificat, ajoute le HTTPS au fichier ci-dessus et redirige le HTTP vers le HTTPS :

```sh
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d monitoring.exemple.com --redirect
sudo certbot renew --dry-run   # vérifie le renouvellement automatique (tous les 90 jours)
```

**Certificat de votre organisme.** Si le certificat vient de votre organisme (autorité interne, certificat acheté), remplacez le contenu du fichier par ceci, avec les chemins de vos fichiers, puis rechargez nginx :

```nginx
server {
    listen 80;
    server_name monitoring.exemple.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name monitoring.exemple.com;
    ssl_certificate     /etc/ssl/ntwrkperf/fullchain.pem;   # certificat suivi des certificats intermédiaires
    ssl_certificate_key /etc/ssl/ntwrkperf/privkey.pem;     # clé privée

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

**Puis**, dans les deux cas, ajoutez ces deux lignes dans `.env` et relancez avec `docker compose up -d` :

```sh
WEB_HOST=127.0.0.1
PUBLIC_URL=https://monitoring.exemple.com
```

La section [Mettre en ligne](README.md#mettre-en-ligne) du README explique le rôle de chaque ligne.

### 6. Alertes par mail (facultatif)

Le plus simple : renseignez la boîte d'envoi dans l'administration, **Paramètres > Notifications > Envoi des mails** (le mot de passe y est chiffré, et un bouton envoie un mail de test). Sinon, dans `.env`. Exemple avec OVH :

```sh
SMTP_HOST=ssl0.ovh.net
SMTP_PORT=465
SMTP_USER=notification@exemple.com
SMTP_PASSWORD=mot-de-passe-de-la-boite
```

Si vous passez par `.env`, relancez avec `docker compose up -d`, puis envoyez un mail de test depuis la même page de l'administration.

### Mettre à jour

```sh
git pull
docker compose up -d --build
```

Les données sont conservées. Les nouveautés de chaque version sont dans le [CHANGELOG](CHANGELOG.md).

À partir de la 1.8.3, `POSTGRES_PASSWORD` est obligatoire dans `.env` : Docker Compose refuse de démarrer sans lui. Si votre base a été créée avec l'ancien mot de passe par défaut, ajoutez simplement `POSTGRES_PASSWORD=monitoring` à `.env` : rien d'autre ne change. Pour en choisir un meilleur ensuite : `docker compose exec db psql -U monitoring -c "ALTER USER monitoring PASSWORD 'nouveau'"`, puis le même dans `.env` et `docker compose up -d`.

À la mise à jour vers la 1.8, la table des mesures est convertie en table partitionnée par jour. C'est automatique, en une seule transaction (en cas d'échec, rien ne change), et prend de quelques secondes à quelques minutes selon le volume : les nouvelles mesures attendent la fin. Prévoyez de la place libre pour le double de la table des mesures le temps de la copie, et faites une sauvegarde avant (section suivante).

### Sauvegarder

Gardez le fichier `.env` et une copie de la base :

```sh
docker compose exec -T db pg_dump -U monitoring monitoring | gzip > sauvegarde-$(date +%F).sql.gz
```

---

## English

Installing takes five minutes. You need a Linux machine with Docker and Docker Compose.

The [README](README.en.md) describes every setting. This guide keeps only the essentials.

### 1. Get the code

```sh
git clone https://github.com/Tybbow/ntwrkperf.git
cd ntwrkperf
```

### 2. Create the configuration file

This command creates the `.env` file with random values:

```sh
cat > .env <<EOF
API_KEY=$(openssl rand -hex 24)
ADMIN_PATH=admin-$(openssl rand -hex 4)
ADMIN_PASSWORD=$(openssl rand -hex 12)
SECRETS_KEY=$(openssl rand -hex 32)
POSTGRES_PASSWORD=$(openssl rand -hex 16)
EOF
cat .env
```

Write down `ADMIN_PATH` and `ADMIN_PASSWORD`: you need them to enter the administration area. Keep a copy of the `.env` file somewhere safe, because `SECRETS_KEY` is required to read back saved credentials.

`POSTGRES_PASSWORD` is set on first start. Changing it later in `.env` does not change the database password.

### 3. Start

```sh
docker compose up -d --build
```

The first build takes a few minutes. The site then answers on <http://localhost:3000> (or `http://<server-address>:3000`).

### 4. Add a first URL

Open `http://localhost:3000/<ADMIN_PATH>`, enter `ADMIN_PASSWORD`, then click **Ajouter une URL** (Add a URL). The first measurements arrive within a minute.

That's all for internal use.

### 5. Go online (optional)

On the Internet, put an HTTPS server in front of the site so the password never travels in clear text. The example uses nginx on Debian or Ubuntu, with `monitoring.example.com` to replace with your own name.

**nginx.** Install it, then create the file `/etc/nginx/sites-available/ntwrkperf`:

```sh
sudo apt install nginx
```

```nginx
server {
    listen 80;
    server_name monitoring.example.com;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Enable it and check the configuration:

```sh
sudo ln -s /etc/nginx/sites-available/ntwrkperf /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
```

**Let's Encrypt certificate (free).** The name must already point to the server, and ports 80 and 443 must be open. Certbot gets the certificate, adds HTTPS to the file above and redirects HTTP to HTTPS:

```sh
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d monitoring.example.com --redirect
sudo certbot renew --dry-run   # checks automatic renewal (every 90 days)
```

**Your organization's certificate.** If the certificate comes from your organization (internal authority, purchased certificate), replace the file's content with this, using the paths of your files, then reload nginx:

```nginx
server {
    listen 80;
    server_name monitoring.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name monitoring.example.com;
    ssl_certificate     /etc/ssl/ntwrkperf/fullchain.pem;   # certificate followed by intermediate certificates
    ssl_certificate_key /etc/ssl/ntwrkperf/privkey.pem;     # private key

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

**Then**, in both cases, add these two lines to `.env` and restart with `docker compose up -d`:

```sh
WEB_HOST=127.0.0.1
PUBLIC_URL=https://monitoring.example.com
```

The [Going online](README.en.md#going-online) section of the README explains each line.

### 6. Email alerts (optional)

The easiest way: enter the sending mailbox in the administration area, **Paramètres > Notifications > Envoi des mails** (the password is encrypted there, and a button sends a test email). Otherwise, in `.env`. Example with OVH:

```sh
SMTP_HOST=ssl0.ovh.net
SMTP_PORT=465
SMTP_USER=notification@example.com
SMTP_PASSWORD=mailbox-password
```

If you use `.env`, restart with `docker compose up -d`, then send a test email from the same administration page (Settings > Notifications > Sending emails).

### Updating

```sh
git pull
docker compose up -d --build
```

Your data is kept. What's new in each version is in the [CHANGELOG](CHANGELOG.md).

From 1.8.3, `POSTGRES_PASSWORD` is required in `.env`: Docker Compose refuses to start without it. If your database was created with the old default password, just add `POSTGRES_PASSWORD=monitoring` to `.env`: nothing else changes. To pick a better one afterwards: `docker compose exec db psql -U monitoring -c "ALTER USER monitoring PASSWORD 'new'"`, then the same in `.env` and `docker compose up -d`.

When updating to 1.8, the measurements table is converted into a table partitioned by day. This is automatic and done in a single transaction (nothing changes if it fails). It takes from a few seconds to a few minutes depending on the volume, and new measurements wait until it ends. Leave free disk space for twice the size of the measurements table while it is copied, and take a backup first (next section).

### Backing up

Keep the `.env` file and a copy of the database:

```sh
docker compose exec -T db pg_dump -U monitoring monitoring | gzip > backup-$(date +%F).sql.gz
```
