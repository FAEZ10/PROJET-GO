# Bataille Navale - Jeu en Temps Reel

Un jeu de bataille navale multijoueur en temps reel, developpe en Go. Chaque instance du programme agit a la fois comme **serveur** (pour recevoir les tirs) et comme **client** (pour attaquer les adversaires).

## Fonctionnalites

### Fonctionnalites Principales
- Grille de jeu 10x10 (configurable jusqu'a 20x20)
- Placement aleatoire des bateaux
- Jeu en **temps reel** (pas de tour par tour)
- Un seul binaire qui agit comme serveur ET client
- Support multi-joueurs (2, 3, 4+ joueurs)
- Interface terminal interactive

### Bateaux Standards
| Bateau | Taille |
|--------|--------|
| Porte-avions | 5 |
| Croiseur | 4 |
| Contre-torpilleur | 3 |
| Sous-marin | 3 |
| Torpilleur | 2 |

### Bonus Implementes

1. **Bateaux en mouvement**
   - Les bateaux peuvent se deplacer apres chaque tir
   - Activable avec le flag `-move`

2. **Tirs speciaux** (3 disponibles par partie)
   - `croix` : Tir en croix (5 cases)
   - `para` : Tir paralysant (bloque une zone pendant 30s)

3. **Messages et profils**
   - Chaque joueur a un profil (nom)
   - Echange de messages entre joueurs

4. **Evenements aleatoires** (toutes les 45 secondes)
   - **Tornade** : Deplace les bateaux
   - **Tempete** : Revele des cases

5. **Partie en plusieurs manches**
   - Configurable avec le flag `-rounds`

## Installation

```bash
# Cloner ou accéder au projet
cd "GO PROJET FINAL"

# Compiler le projet
go build -o battleship

# Ou lancer directement
go run main.go
```

## Utilisation

### Lancer le jeu

```bash
# Lancement basique (port 8080)
./battleship

# Avec options
./battleship -port 8081 -name "Capitaine" -size 12 -move -rounds 3

# Avec adversaires prédéfinis
./battleship -port 8081 192.168.1.10:8080 192.168.1.11:8082
```

### Options disponibles

| Flag | Description | Defaut |
|------|-------------|--------|
| `-port` | Port du serveur | 8080 |
| `-name` | Nom du joueur | (demande) |
| `-size` | Taille du plateau (10-20) | 10 |
| `-move` | Activer le deplacement des bateaux | false |
| `-rounds` | Nombre de manches | 1 |

### Commandes en jeu

| Commande | Description |
|----------|-------------|
| `tir <coord>` | Tir normal (ex: `tir A5`) |
| `tir <coord> croix` | Tir en croix |
| `tir <coord> para` | Tir paralysant |
| `cibler <n>` | Selectionner l'adversaire n |
| `ajouter <addr>` | Ajouter un adversaire |
| `msg <texte>` | Envoyer un message |
| `actualiser` | Rafraichir l'affichage |
| `quit` | Quitter le jeu |

### Raccourcis

Vous pouvez aussi taper directement les coordonnées :
- `A5` équivaut à `tir A5`
- `B3 croix` équivaut à `tir B3 croix`

## API REST

Le serveur expose les routes suivantes :

### Routes Principales

#### `GET /board`
Retourne l'etat du plateau (sans reveler les bateaux non touches).

```json
{
  "size": 10,
  "grid": [[0,0,1,2,...], ...]
}
```

Codes des cases :
- `0` : Case vide (non touchee)
- `1` : Tir dans l'eau
- `2` : Bateau touche
- `4` : Bateau coule
- `5` : Case paralysee

#### `GET /boats`
Retourne le nombre de bateaux a flot.

```json
{
  "count": 4,
  "total": 5,
  "boats": [
    {"name": "Porte-avions", "size": 5, "hits": 2, "sunk": false, "alive": true}
  ],
  "game_over": false
}
```

#### `POST /hit`
Effectue un tir sur le plateau.

**Requête :**
```json
{
  "x": 3,
  "y": 5,
  "type": "normal",
  "attacker": "Joueur1"
}
```

Types de tirs : `normal`, `cross`, `paralyze`

**Réponse :**
```json
{
  "results": [{"x": 3, "y": 5, "result": 2, "ship_sunk": false}],
  "message": "Touche !",
  "ship_sunk": false,
  "game_over": false
}
```

#### `GET /hits`
Retourne l'historique des tirs reçus.

```json
[
  {"x": 3, "y": 5, "result": 2, "timestamp": "2024-01-15T10:30:00Z", "attacker": "Joueur2"}
]
```

### Routes Bonus

| Route | Methode | Description |
|-------|---------|-------------|
| `/profile` | GET | Profil du joueur |
| `/message` | POST | Envoyer un message |
| `/status` | GET | Statut du joueur |

## Exemple de Partie

### Joueur 1 (192.168.1.10)
```bash
./battleship -port 8080 -name "Amiral"
```

### Joueur 2 (192.168.1.11)
```bash
./battleship -port 8080 -name "Capitaine" 192.168.1.10:8080
```

### Joueur 3 (192.168.1.12)
```bash
./battleship -port 8080 -name "Matelot" 192.168.1.10:8080 192.168.1.11:8080
```

## Interface

```
--------------------------------
BATAILLE NAVALE - Amiral
--------------------------------
Bateaux restants: 5/5
Tirs speciaux: 3 disponibles

Adversaires (2):
-> [1] 192.168.1.11:8080 - Capitaine (Bateaux: 4) [EN VIE]
  [2] 192.168.1.12:8080 - Matelot (Bateaux: 5) [EN VIE]

VOTRE ZONE NAVALE
   A  B  C  D  E  F  G  H  I  J
 1 B  B  B  B  B  .  .  .  .  .
 2 .  .  .  .  .  .  B  .  .  .
 ...

CIBLE: Capitaine (192.168.1.11:8080)
   A  B  C  D  E  F  G  H  I  J
 1 .  .  O  .  .  .  .  .  .  .
 2 .  .  .  X  X  .  .  .  .  .
 ...

NOTIFICATIONS:
  - Tir sur 192.168.1.11:8080 en D2 (normal)...
  - Touche !

> _
```

## Architecture

```
battleship/
├── main.go           # Point d'entrée
├── game/
│   ├── board.go      # Plateau de jeu et logique
│   └── player.go     # Profil joueur et état du jeu
├── server/
│   └── server.go     # Serveur HTTP REST
├── client/
│   └── client.go     # Client HTTP
├── ui/
│   └── tui.go        # Interface terminal
├── go.mod
└── README.md
```

## Tests

Pour tester en local avec plusieurs instances :

```bash
# Terminal 1
./battleship -port 8080 -name "Joueur1"

# Terminal 2
./battleship -port 8081 -name "Joueur2" localhost:8080

# Terminal 3
./battleship -port 8082 -name "Joueur3" localhost:8080 localhost:8081
```

## Legende des Symboles

| Symbole | Signification |
|---------|---------------|
| `.` | Case vide |
| `B` | Votre bateau |
| `O` | Tir dans l'eau |
| `X` | Bateau touche |
| `S` | Bateau coule |
| `*` | Zone paralysee |

## Equipe

Projet realise pour l'ESGI.

## Licence

Ce projet est un projet academique.

