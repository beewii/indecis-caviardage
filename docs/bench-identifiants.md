# Mesure du masquage des identifiants structurés

Ce rapport est produit par `make bench-identifiants`. Il ne se modifie pas à la main.

Un identifiant structuré se reconnaît à sa forme : une adresse électronique, un numéro de téléphone, un IBAN. La mesure écrit 3465 valeurs fictives, chacune dans une ligne de texte, et compte celles qui sortent masquées en entier. Une valeur dont une seule lettre ou un seul chiffre reste lisible compte comme non masquée. Les espaces et la ponctuation ne comptent pas.

Chaque valeur est lue deux fois.

- **Expressions seules** : les expressions régulières et les clés de contrôle de go-anon, sans modèle. C'est ce qui protège ces identifiants quand le moteur de détection est le CRF, le réglage par défaut du plugin de Xolo, pour autant qu'il emploie cette version de go-anon.
- **Avec le modèle** : le modèle de masquage puis les mêmes expressions, comme les applique indecis-caviardage et le moteur `indecis` de Xolo. Les lignes sont mêlées en documents de 30 lignes, que le modèle lit d'un bloc.

| | |
| --- | --- |
| go-anon | v0.7.1 |
| indecis-ner | v0.4.0 |
| Modèle | `work-fam-p576`, int8 |
| Tirage | graine 1, 5 valeurs par forme et par ligne |

## Types que go-anon reconnaît par leur forme

| Type | Valeurs | Expressions seules | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | ---: | ---: | ---: | ---: |
| Courriel | 375 | 100,0 % | 100,0 % | 100,0 % |
| Téléphone | 585 | 100,0 % | 100,0 % | 100,0 % |
| IBAN | 270 | 100,0 % | 100,0 % | 100,0 % |
| SIRET | 180 | 100,0 % | 100,0 % | 100,0 % |
| SIREN | 140 | 92,9 % | 100,0 % | 100,0 % |
| Adresse IPv4 | 60 | 100,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | 140 | 100,0 % | 100,0 % | 100,0 % |
| Secret | 485 | 100,0 % | 100,0 % | 100,0 % |
| Numéro de sécurité sociale (NIR) | 135 | 100,0 % | 100,0 % | 100,0 % |
| Plaque d'immatriculation | 45 | 100,0 % | 100,0 % | 100,0 % |
| Carte bancaire | 90 | 94,4 % | 100,0 % | 100,0 % |
| Numéro de TVA | 90 | 100,0 % | 100,0 % | 100,0 % |
| **Ensemble** | 2595 | 99,4 % | 100,0 % | 100,0 % |

Sur les 2580 valeurs masquées en entier par les expressions, 2577 portent le type attendu.

### Par forme d'écriture

| Type | Forme | Valeurs | Expressions seules | En partie | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Courriel | prenom.nom@domaine | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | avec chiffres, tiret, souligné | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | avec +étiquette | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | sous-domaine (@sante.gouv.fr) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | tiret après le premier point (@mail.chu-dijon.fr) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | en capitales | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | extension longue (.avocat, .sante.fr) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | partie locale accentuée | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | entre chevrons | 10 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Courriel | coupé par un saut de ligne | 5 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 06 12 34 56 78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 06.12.34.56.78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 06-12-34-56-78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 0612345678 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | fixe, 01 23 45 67 89 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | espaces insécables | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | +33 6 12 34 56 78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | +33612345678 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | +33 (0)6 12 34 56 78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | 0033 6 12 34 56 78 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | numéro vert, 0 800 123 456 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | outre-mer, 0262 12 34 56 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Téléphone | étranger (+44, +32, +1, +41, +49) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | français, groupes de 4 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | français, sans espace | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | français, espaces insécables | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | français, en minuscules | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | étranger, groupes de 4 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| IBAN | étranger, sans espace | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIRET | 12345678900012 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIRET | 123 456 789 00012 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIRET | 123456789 00012 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIRET | espaces insécables | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIREN | 123456789 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| SIREN | 123 456 789 | 45 | 88,9 % | 0,0 % | 100,0 % | 100,0 % |
| SIREN | espaces insécables | 45 | 88,9 % | 2,2 % | 100,0 % | 100,0 % |
| SIREN | après RCS et la ville | 5 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv4 | 192.168.1.10 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv4 | avec port, dans une URL | 15 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | complète | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | abrégée (::) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | en capitales | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Adresse IPv6 | entre crochets, avec port | 5 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | JWT | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé OpenAI (sk-proj-) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé Anthropic (sk-ant-) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé AWS (AKIA) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton GitHub (ghp_) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton GitHub (github_pat_) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton Slack (xoxb-) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé Stripe (sk_live_) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | clé Google (AIza) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton GitLab (glpat-) | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | jeton Bearer | 10 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | mot de passe, NOM=valeur en début de ligne | 10 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Secret | mot de passe, YAML, JSON, URL | 15 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Numéro de sécurité sociale (NIR) | 1 85 05 21 231 123 45 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Numéro de sécurité sociale (NIR) | 185052123112345 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Numéro de sécurité sociale (NIR) | 1850521231123 45 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Plaque d'immatriculation | AB-123-CD | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Carte bancaire | 4970 1234 5678 9012 | 45 | 88,9 % | 0,0 % | 100,0 % | 100,0 % |
| Carte bancaire | 4970123456789012 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Numéro de TVA | FR12123456789 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| Numéro de TVA | FR 12 123456789 | 45 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |

« En partie » compte les valeurs dont les expressions masquent un morceau et laissent le reste lisible.

### Par ligne d'écriture

| Ligne | Valeurs | Expressions seules | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | ---: | ---: | ---: | ---: |
| champ de formulaire | 280 | 100,0 % | 100,0 % | 100,0 % |
| dans une phrase | 280 | 100,0 % | 100,0 % | 100,0 % |
| en fin de phrase | 280 | 100,0 % | 100,0 % | 100,0 % |
| entre parenthèses | 280 | 100,0 % | 100,0 % | 100,0 % |
| collé au libellé | 280 | 100,0 % | 100,0 % | 100,0 % |
| seul sur la ligne | 280 | 100,0 % | 100,0 % | 100,0 % |
| ligne de CSV | 280 | 100,0 % | 100,0 % | 100,0 % |
| tableau, tabulations | 280 | 100,0 % | 100,0 % | 100,0 % |
| colonnes séparées par une espace | 280 | 94,6 % | 100,0 % | 100,0 % |

### Ce que les expressions laissent lisible

Un exemple par forme que les expressions ne masquent pas toujours en entier.

- SIREN, 123 456 789 (5 sur 45) : `12 765 986 633 2024 validé` donne `12 765 986 633 2024 validé`
- SIREN, espaces insécables (5 sur 45) : `12 567 612 346 2024 validé` donne `12 567 612 346 2024 validé`
- Carte bancaire, 4970 1234 5678 9012 (5 sur 45) : `12 4533 0004 6926 6926 2024 validé` donne `12 4533 0004 6926 6926 2024 validé`

### Ce qui reste lisible avec le modèle

Un exemple par forme que le modèle et les expressions ne masquent pas toujours en entier, à prudence 5.


## Identifiants reconnus à leur libellé

Une date de naissance, un numéro RPPS ou un numéro de passeport ont la forme de n'importe quelle date ou de n'importe quel numéro. go-anon ne les reconnaît qu'annoncés par leur libellé (« né le », « RPPS », « Passeport n° »). Sans libellé sur la ligne, ils restent au modèle.

| Type | Forme | Valeurs | Expressions seules | En partie | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Date de naissance | 12/03/1980 | 45 | 55,6 % | 0,0 % | 100,0 % | 100,0 % |
| Date de naissance | 12 mars 1980 | 45 | 55,6 % | 0,0 % | 100,0 % | 100,0 % |
| Date de naissance | 1980-03-12 | 45 | 55,6 % | 0,0 % | 97,8 % | 100,0 % |
| Identifiant de santé | RPPS, 11 chiffres | 45 | 55,6 % | 0,0 % | 97,8 % | 100,0 % |
| Identifiant de santé | FINESS, 9 chiffres | 45 | 64,4 % | 0,0 % | 97,8 % | 100,0 % |
| Identifiant de santé | numéro de patient (IPP), 10 chiffres | 45 | 55,6 % | 0,0 % | 100,0 % | 100,0 % |
| Pièce et dossier | passeport, 12AB34567 | 45 | 55,6 % | 0,0 % | 97,8 % | 97,8 % |
| Pièce et dossier | rôle du tribunal, RG 23/01234 | 15 | 100,0 % | 0,0 % | 100,0 % | 100,0 % |
| **Ensemble** | | 330 | 58,8 % | 0,0 % | 98,8 % | 99,7 % |

### Par ligne d'écriture

| Ligne | Valeurs | Expressions seules | Avec le modèle, prudence 3 | Avec le modèle, prudence 5 |
| --- | ---: | ---: | ---: | ---: |
| champ de formulaire | 40 | 100,0 % | 100,0 % | 100,0 % |
| dans une phrase | 40 | 100,0 % | 100,0 % | 100,0 % |
| en fin de phrase | 35 | 100,0 % | 100,0 % | 100,0 % |
| entre parenthèses | 40 | 100,0 % | 100,0 % | 100,0 % |
| collé au libellé | 35 | 100,0 % | 100,0 % | 100,0 % |
| seul sur la ligne | 35 | 2,9 % | 100,0 % | 100,0 % |
| ligne de CSV | 35 | 0,0 % | 88,6 % | 97,1 % |
| tableau, tabulations | 35 | 5,7 % | 100,0 % | 100,0 % |
| colonnes séparées par une espace | 35 | 2,9 % | 100,0 % | 100,0 % |

### Ce que les expressions laissent lisible

- Date de naissance, 12/03/1980 (20 sur 45) : `26/10/1980` donne `26/10/1980`
- Date de naissance, 12 mars 1980 (20 sur 45) : `2 septembre 1964` donne `2 septembre 1964`
- Date de naissance, 1980-03-12 (20 sur 45) : `1995-02-05` donne `1995-02-05`
- Identifiant de santé, RPPS, 11 chiffres (20 sur 45) : `10749051081` donne `10749051081`
- Identifiant de santé, FINESS, 9 chiffres (16 sur 45) : `940235094` donne `940235094`
- Identifiant de santé, numéro de patient (IPP), 10 chiffres (20 sur 45) : `1387699321` donne `1387699321`
- Pièce et dossier, passeport, 12AB34567 (20 sur 45) : `90NH50395` donne `90NH50395`

Un exemple par forme que le modèle laisse lisible, en entier ou en partie, à prudence 5.

- Pièce et dossier, passeport, 12AB34567 (1 sur 45) : `12;03DW28635;en cours` donne `12;03DW28635;en cours`

## Faux positifs : ce qui ressemble à un identifiant

Ces valeurs ne désignent personne. La colonne donne la part de celles que les expressions masquent, en entier ou en partie, et le type qu'elles leur donnent.

| Valeur | Forme | Valeurs | Masquées par les expressions | Prises pour | Masquées avec le modèle, prudence 3 | Masquées avec le modèle, prudence 5 |
| --- | --- | ---: | ---: | --- | ---: | ---: |
| Référence chiffrée | 9 chiffres (gabarit SIREN) | 45 | 6,7 % | SIREN | 100,0 % | 100,0 % |
| Référence chiffrée | 14 chiffres (gabarit SIRET) | 45 | 6,7 % | SIRET | 100,0 % | 100,0 % |
| Référence chiffrée | 10 chiffres commençant par 0 (gabarit téléphone) | 45 | 100,0 % | PHONE | 100,0 % | 100,0 % |
| Référence chiffrée | code-barres EAN-13 | 45 | 0,0 % |  | 100,0 % | 100,0 % |
| Référence chiffrée | gabarit IBAN, clé fausse | 45 | 2,2 % | PHONE | 100,0 % | 100,0 % |
| Date et heure | date à points, 03.02.2024 | 45 | 4,4 % | PHONE | 100,0 % | 100,0 % |
| Date et heure | heure, 08:30:15 | 45 | 0,0 % |  | 53,3 % | 64,4 % |
| Notation technique | version logicielle, 4.12.0.3 | 45 | 100,0 % | IPV4 | 100,0 % | 100,0 % |
| Notation technique | OID (HL7, DICOM) | 45 | 0,0 % |  | 100,0 % | 100,0 % |
| Notation technique | adresse MAC | 45 | 0,0 % |  | 71,1 % | 77,8 % |
| Notation technique | UUID | 45 | 0,0 % |  | 100,0 % | 100,0 % |
| Notation technique | code, opérateur :: | 45 | 0,0 % |  | 13,3 % | 13,3 % |
| **Ensemble** | | 540 | 18,3 % | | 86,5 % | 88,0 % |

## Limites de la mesure

- Les valeurs sont fictives et tirées au hasard, avec des clés de contrôle valides. Les formes d'écriture ont été choisies par l'auteur de la mesure, qui connaissait les expressions : elles ne reflètent pas la fréquence de chaque forme dans de vrais documents.
- Une ligne ne porte qu'une valeur. La mesure ne dit rien d'un document où un identifiant est coupé par la mise en page, ou d'un PDF dont l'extraction du texte sépare les chiffres.
- Le modèle lit des lignes sans rapport entre elles. Dans un vrai document, le contexte l'aide ou le gêne autrement.
- Avec le modèle, la colonne compte ce qui est masqué, pas ce qui l'est à raison : le dernier tableau montre qu'il masque aussi presque tout ce qui ressemble à un numéro.
