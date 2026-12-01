# Mesure du masquage des identifiants structurés

Ce rapport est produit par `make bench-identifiants`. Il ne se modifie pas à la main.

Un identifiant structuré se reconnaît à sa forme : une adresse électronique, un numéro de téléphone, un IBAN. La mesure écrit 3465 valeurs fictives, chacune dans une ligne de texte, et compte celles qui sortent masquées en entier. Une valeur dont une seule lettre ou un seul chiffre reste lisible compte comme non masquée. Les espaces et la ponctuation ne comptent pas.

Chaque valeur est lue deux fois.

- **Expressions seules** : les expressions régulières et les clés de contrôle de go-anon, sans modèle. C'est ce qui protège ces identifiants quand le moteur de détection est le CRF, le réglage par défaut du plugin de Xolo.
- **Avec le modèle** : le modèle de masquage puis les mêmes expressions, comme les applique indecis-caviardage et le moteur `indecis` de Xolo. Les lignes sont mêlées en documents de 30 lignes, que le modèle lit d'un bloc.

| | |
| --- | --- |
| go-anon | v0.6.0 |
| indecis-ner | v0.4.0 |
| Modèle | `work-fam-p576`, int8 |
| Tirage | graine 1, 5 valeurs par forme et par ligne |

## Types que go-anon reconnaît par leur forme

| Type | Valeurs | Expressions seules | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | ---: | ---: | ---: | ---: |
| Courriel | 375 | 74,7 % | 100,0 % | 100,0 % |
| Téléphone | 585 | 67,5 % | 96,1 % | 97,9 % |
| IBAN | 270 | 82,2 % | 100,0 % | 100,0 % |
| SIRET | 180 | 100,0 % | 91,7 % | 96,1 % |
| SIREN | 140 | 32,1 % | 100,0 % | 100,0 % |
| Adresse IPv4 | 60 | 100,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | 140 | 32,1 % | 80,0 % | 89,3 % |
| Secret | 395 | 96,2 % | 99,7 % | 99,7 % |
| **Ensemble** | 2145 | 74,9 % | 96,9 % | 98,4 % |

Sur les 1607 valeurs masquées en entier par les expressions, 1602 portent le type attendu.

### Par forme d'écriture

| Type | Forme | Valeurs | Expressions seules | En partie | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Courriel | prenom.nom@domaine | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | avec chiffres, tiret, souligné | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | avec +étiquette | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | sous-domaine (@sante.gouv.fr) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | tiret après le premier point (@mail.chu-dijon.fr) | 45 | 0,0 % | 100,0 % | 100,0 % | 100,0 % |
| Courriel | en capitales | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | extension longue (.avocat, .sante.fr) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | partie locale accentuée | 45 | 0,0 % | 100,0 % | 100,0 % | 100,0 % |
| Courriel | entre chevrons | 10 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | coupé par un saut de ligne | 5 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 06 12 34 56 78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 06.12.34.56.78 | 45 | 0,0 % | 100,0 % | 100,0 % | 100,0 % |
| Téléphone | 06-12-34-56-78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 0612345678 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | fixe, 01 23 45 67 89 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | espaces insécables | 45 | 100,0 % | 0,0 % | 91,1 % | 100,0 % |
| Téléphone | +33 6 12 34 56 78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | +33612345678 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | +33 (0)6 12 34 56 78 | 45 | 0,0 % | 2,2 % | 75,6 % | 88,9 % |
| Téléphone | 0033 6 12 34 56 78 | 45 | 0,0 % | 2,2 % | 100,0 % | 100,0 % |
| Téléphone | numéro vert, 0 800 123 456 | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | outre-mer, 0262 12 34 56 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | étranger (+44, +32, +1, +41, +49) | 45 | 77,8 % | 0,0 % | 82,2 % | 84,4 % |
| IBAN | français, groupes de 4 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | français, sans espace | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | français, espaces insécables | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | français, en minuscules | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | étranger, groupes de 4 | 45 | 97,8 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | étranger, sans espace | 45 | 95,6 % | 0,0 % | 100,0 % | 100,0 % |
| SIRET | 12345678900012 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIRET | 123 456 789 00012 | 45 | 100,0 % | 0,0 % | 88,9 % | 95,6 % |
| SIRET | 123456789 00012 | 45 | 100,0 % | 0,0 % | 91,1 % | 100,0 % |
| SIRET | espaces insécables | 45 | 100,0 % | 0,0 % | 86,7 % | 88,9 % |
| SIREN | 123456789 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIREN | 123 456 789 | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIREN | espaces insécables | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIREN | après RCS et la ville | 5 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv4 | 192.168.1.10 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv4 | avec port, dans une URL | 15 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | complète | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | abrégée (::) | 45 | 0,0 % | 100,0 % | 66,7 % | 84,4 % |
| Adresse IPv6 | en capitales | 45 | 0,0 % | 100,0 % | 71,1 % | 82,2 % |
| Adresse IPv6 | entre crochets, avec port | 5 | 0,0 % | 100,0 % | 100,0 % | 100,0 % |
| Secret | JWT | 45 | 100,0 % | 0,0 % | 97,8 % | 97,8 % |
| Secret | clé OpenAI (sk-proj-) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé Anthropic (sk-ant-) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé AWS (AKIA) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton GitHub (ghp_) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton GitHub (github_pat_) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton Slack (xoxb-) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé Stripe (sk_live_) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton Bearer | 10 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | mot de passe, NOM=valeur en début de ligne | 10 | 50,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | mot de passe, YAML, JSON, URL | 15 | 33,3 % | 0,0 % | 100,0 % | 100,0 % |

« En partie » compte les valeurs dont les expressions masquent un morceau et laissent le reste lisible.

### Par ligne d'écriture

| Ligne | Valeurs | Expressions seules | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | ---: | ---: | ---: | ---: |
| champ de formulaire | 230 | 75,7 % | 96,1 % | 98,3 % |
| collé au libellé | 230 | 75,2 % | 97,0 % | 97,8 % |
| colonnes séparées par une espace | 230 | 73,9 % | 98,3 % | 99,6 % |
| dans une phrase | 230 | 75,7 % | 96,1 % | 98,7 % |
| en fin de phrase | 230 | 75,7 % | 96,5 % | 98,7 % |
| entre parenthèses | 230 | 75,7 % | 97,8 % | 97,8 % |
| ligne de CSV | 230 | 76,1 % | 93,9 % | 97,4 % |
| seul sur la ligne | 230 | 75,7 % | 97,0 % | 97,4 % |
| tableau, tabulations | 230 | 75,7 % | 98,3 % | 99,1 % |

### Ce que les expressions laissent lisible

Un exemple par forme que les expressions ne masquent pas toujours en entier.

- Courriel, tiret après le premier point (@mail.chu-dijon.fr) (45 sur 45) : `Courriel : sophie.dumas@paris.avocats-conseil.fr` donne `Courriel : ██████████████████████████-conseil.fr`
- Courriel, partie locale accentuée (45 sur 45) : `Courriel : rené.bertrand@orange.fr` donne `Courriel : rené███████████████████`
- Courriel, coupé par un saut de ligne (5 sur 5) : `Tél accueil : standard - mél : mathieu.marchand@cabinet-⏎marchand-associes.fr` donne `Tél accueil : standard - mél : mathieu.marchand@cabinet-⏎marchand-associes.fr`
- Téléphone, 06.12.34.56.78 (45 sur 45) : `Tél. : 06.71.21.76.28` donne `Tél. : ███████████.28`
- Téléphone, +33 (0)6 12 34 56 78 (45 sur 45) : `Tél. : +33 (0)7 79 76 39 91` donne `Tél. : +33 (0)7 79 76 39 91`
- Téléphone, 0033 6 12 34 56 78 (45 sur 45) : `Tél. : 0033 7 06 04 07 16` donne `Tél. : 0033 7 06 04 07 16`
- Téléphone, numéro vert, 0 800 123 456 (45 sur 45) : `Tél. : 0 803 946 278` donne `Tél. : 0 803 946 278`
- Téléphone, étranger (+44, +32, +1, +41, +49) (10 sur 45) : `Tél. : +1 (212) 555-1977` donne `Tél. : +1 (212) 555-1977`
- IBAN, français, en minuscules (45 sur 45) : `IBAN : fr80 5305 5299 0782 1181 0682 549` donne `IBAN : fr80 5305 5299 0782 1181 0682 549`
- IBAN, étranger, groupes de 4 (1 sur 45) : `12 LU64 9803 9753 4247 4087 2024 validé` donne `12 LU64 9803 9753 4247 4087 2024 validé`
- IBAN, étranger, sans espace (2 sur 45) : `12 LU159236871678697409 2024 validé` donne `12 LU159236871678697409 2024 validé`
- SIREN, 123 456 789 (45 sur 45) : `SIREN : 505 017 251` donne `SIREN : 505 017 251`
- SIREN, espaces insécables (45 sur 45) : `SIREN : 444 470 819` donne `SIREN : 444 470 819`
- SIREN, après RCS et la ville (5 sur 5) : `SARL au capital de 8 000 € - RCS Dijon B 898 316 351` donne `SARL au capital de 8 000 € - RCS Dijon B 898 316 351`
- Adresse IPv6, abrégée (::) (45 sur 45) : `Adresse IP : 2001:db8:fc04::3ad5` donne `Adresse IP : ███████████████3ad5`
- Adresse IPv6, en capitales (45 sur 45) : `Adresse IP : 2001:DB8:C83C::459D` donne `Adresse IP : ███████████████459D`
- Adresse IPv6, entre crochets, avec port (5 sur 5) : `Connexion depuis [2001:db8:bda7::314f]:8443 refusée.` donne `Connexion depuis [███████████████314f]:8443 refusée.`
- Secret, mot de passe, NOM=valeur en début de ligne (5 sur 10) : `export API_TOKEN=tkTc5Ndv0**dU0z!AoQ` donne `export API_TOKEN=tkTc5Ndv0**dU0z!AoQ`
- Secret, mot de passe, YAML, JSON, URL (10 sur 15) : `  password: RzyTQ18oTh07JywK4G` donne `  password: RzyTQ18oTh07JywK4G`

### Ce qui reste lisible avec le modèle

Un exemple par forme que le modèle et les expressions ne masquent pas toujours en entier, à prudence 5.

- Téléphone, +33 (0)6 12 34 56 78 (5 sur 45) : `Tél.:+33 (0)6 50 54 62 19` donne `Tél.:+33 (███████████████`
- Téléphone, étranger (+44, +32, +1, +41, +49) (7 sur 45) : `Tél. : +1 (212) 555-1977` donne `Tél. : +1 (███) ████████`
- SIRET, 123 456 789 00012 (2 sur 45) : `SIRET : 538 886 870 00046` donne `SIRET : ███████ 870 █████`
- SIRET, espaces insécables (5 sur 45) : `SIRET : 637 220 526 00080` donne `SIRET : ███ 220 526 00080`
- Adresse IPv6, abrégée (::) (7 sur 45) : `Le dossier mentionne l'adresse IP 2001:db8:b1fd::cd42.` donne `Le dossier mentionne l'adresse IP █████████████::cd42.`
- Adresse IPv6, en capitales (8 sur 45) : `Nous avons bien noté l'adresse IP 2001:DB8:A13D::1393 et mis le dossier à jour.` donne `Nous avons bien noté l'adresse IP ████:████████::1393 et mis le dossier à jour.`
- Secret, JWT (1 sur 45) : `12 eyJNN8d8IoBK_v9wLyw2z2NSmPav0JFb1f_m.eyJNrHLYzFIp1eGZ7d4RE0NAD8FWT7X-OQ3k1g8LlOq-Fs5-a0l2N_f0l7iScoa.D_1u9aA2J9Nd3J5B099K0Ttvh7lR1rhMY-GKxwHO096 2024 validé` donne `███████████████████████████████████████████████████████████████████████████████████████████████████████.D_██████████████████████████████████████████████ ██████`

## Identifiants sans expression dédiée

go-anon n'a pas d'expression pour ces identifiants. Sans modèle, ils restent lisibles, sauf rencontre avec l'expression d'un autre type.

| Type | Forme | Valeurs | Expressions seules | En partie | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Numéro de sécurité sociale (NIR) | 1 85 05 21 231 123 45 | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Numéro de sécurité sociale (NIR) | 185052123112345 | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Numéro de sécurité sociale (NIR) | 1850521231123 45 | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Date de naissance | 12/03/1980 | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Date de naissance | 12 mars 1980 | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Date de naissance | 1980-03-12 | 45 | 0,0 % | 0,0 % | 95,6 % | 100,0 % |
| Carte bancaire | 4970 1234 5678 9012 | 45 | 0,0 % | 0,0 % | 97,8 % | 97,8 % |
| Carte bancaire | 4970123456789012 | 45 | 0,0 % | 0,0 % | 97,8 % | 100,0 % |
| Identifiant de santé | RPPS, 11 chiffres | 45 | 0,0 % | 0,0 % | 97,8 % | 100,0 % |
| Identifiant de santé | FINESS, 9 chiffres | 45 | 11,1 % | 0,0 % | 100,0 % | 100,0 % |
| Identifiant de santé | numéro de patient (IPP), 10 chiffres | 45 | 0,0 % | 0,0 % | 97,8 % | 100,0 % |
| Numéro de TVA | FR12123456789 | 45 | 0,0 % | 0,0 % | 93,3 % | 97,8 % |
| Numéro de TVA | FR 12 123456789 | 45 | 0,0 % | 100,0 % | 91,1 % | 97,8 % |
| Pièce et dossier | passeport, 12AB34567 | 45 | 0,0 % | 0,0 % | 91,1 % | 95,6 % |
| Pièce et dossier | plaque, AB-123-CD | 45 | 0,0 % | 0,0 % | 95,6 % | 100,0 % |
| Pièce et dossier | rôle du tribunal, RG 23/01234 | 15 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret sans expression | clé Google (AIza) | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret sans expression | jeton GitLab (glpat-) | 45 | 0,0 % | 0,0 % | 100,0 % | 100,0 % |
| **Ensemble** | | 780 | 0,6 % | 5,8 % | 97,6 % | 99,4 % |

Un exemple par forme que le modèle laisse lisible, en entier ou en partie, à prudence 5.

- Carte bancaire, 4970 1234 5678 9012 (1 sur 45) : `Carte n°:5132 6269 0495 4007` donne `Carte n°:5132 ██████████████`
- Numéro de TVA, FR12123456789 (1 sur 45) : `TVA:FR66966688632` donne `TVA:FR66966688632`
- Numéro de TVA, FR 12 123456789 (1 sur 45) : `TVA:FR 09 742246812` donne `TVA:FR ████████████`
- Pièce et dossier, passeport, 12AB34567 (2 sur 45) : `61PK76419` donne `61PK76419`

## Faux positifs : ce qui ressemble à un identifiant

Ces valeurs ne désignent personne. La colonne donne la part de celles que les expressions masquent, en entier ou en partie, et le type qu'elles leur donnent.

| Valeur | Forme | Valeurs | Masquées par les expressions | Prises pour | Masquées avec le modèle, prudence 3 | Masquées avec le modèle, prudence 5 |
| --- | --- | ---: | ---: | --- | ---: | ---: |
| Référence chiffrée | 9 chiffres (gabarit SIREN) | 45 | 8,9 % | SIREN | 97,8 % | 100,0 % |
| Référence chiffrée | 14 chiffres (gabarit SIRET) | 45 | 8,9 % | SIRET | 97,8 % | 100,0 % |
| Référence chiffrée | 10 chiffres commençant par 0 (gabarit téléphone) | 45 | 100,0 % | PHONE | 100,0 % | 100,0 % |
| Référence chiffrée | code-barres EAN-13 | 45 | 0,0 % |  | 93,3 % | 100,0 % |
| Référence chiffrée | gabarit IBAN, clé fausse | 45 | 0,0 % |  | 100,0 % | 100,0 % |
| Date et heure | date à points, 03.02.2024 | 45 | 4,4 % | PHONE | 97,8 % | 100,0 % |
| Date et heure | heure, 08:30:15 | 45 | 0,0 % |  | 48,9 % | 66,7 % |
| Notation technique | version logicielle, 4.12.0.3 | 45 | 100,0 % | IPV4 | 100,0 % | 100,0 % |
| Notation technique | OID (HL7, DICOM) | 45 | 100,0 % | IPV4 | 100,0 % | 100,0 % |
| Notation technique | adresse MAC | 45 | 0,0 % |  | 68,9 % | 77,8 % |
| Notation technique | UUID | 45 | 0,0 % |  | 100,0 % | 100,0 % |
| Notation technique | code, opérateur :: | 45 | 100,0 % | IPV6 | 100,0 % | 100,0 % |
| **Ensemble** | | 540 | 35,2 % | | 92,0 % | 95,4 % |

## Limites de la mesure

- Les valeurs sont fictives et tirées au hasard, avec des clés de contrôle valides. Les formes d'écriture ont été choisies par l'auteur de la mesure, qui connaissait les expressions : elles ne reflètent pas la fréquence de chaque forme dans de vrais documents.
- Une ligne ne porte qu'une valeur. La mesure ne dit rien d'un document où un identifiant est coupé par la mise en page, ou d'un PDF dont l'extraction du texte sépare les chiffres.
- Le modèle lit des lignes sans rapport entre elles. Dans un vrai document, le contexte l'aide ou le gêne autrement.
- Avec le modèle, la colonne compte ce qui est masqué, pas ce qui l'est à raison : le dernier tableau montre qu'il masque aussi presque tout ce qui ressemble à un numéro.
