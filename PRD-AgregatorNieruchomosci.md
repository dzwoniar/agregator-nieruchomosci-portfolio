# Agregator Nieruchomości — Product Requirements Document

| Field | Value |
| --- | --- |
| Project | Agregator Nieruchomości, wersja portfolio |
| Version | 1.0 |
| Date | 29 listopada 2026 |
| Author | Codex, na podstawie briefu użytkownika |
| Status | Draft |

## 1. Overview / Problem Statement

Ogłoszenia dotyczące jednego mieszkania mogą pojawiać się w kilku źródłach z różnymi cenami i identyfikatorami. Osoba szukająca lokalu musi wtedy powtarzać wyszukiwanie, rozpoznawać duplikaty i sprawdzać, która publikacja nadal jest aktualna. Aplikacja webowa zbiera dane z dwóch przykładowych feedów, prezentuje wspólny katalog, grupuje wiarygodnie rozpoznane duplikaty i pokazuje alerty o nowych lokalach pasujących do zapisanych filtrów. Pierwsza wersja to uruchamialne demo GitHub, które pokazuje agencji marketingowej pracującej z klientami z branży nieruchomości, jak dane z osobnych katalogów stają się jednym produktem dla odbiorcy.

## 2. Goals and Non-Goals

**Cele v1**

- Zademonstrować dwa rzeczywiście różne kontrakty wejściowe i wspólny model danych dla warszawskich mieszkań na sprzedaż z rynku wtórnego.
- Pokazać jedną kartę zweryfikowanego duplikatu z ceną każdej aktywnej publikacji, różnicą cen i informacją o ich źródłach.
- Pozwolić odbiorcy w ciągu 3 minut zapisać filtr, uruchomić przykładowy import i zobaczyć dokładnie jeden alert o nowym pasującym lokalu.
- Udostępnić powtarzalne uruchomienie na czystej maszynie z Docker Compose oraz test scenariusza od feedu do alertu.

**Zakres odłożony po v1**

- **P1** — historia zmian ceny na wykresie, powiadomienia przez jeden zewnętrzny kanał oraz ocena ceny względem porównywalnych danych. Ocena cenowa uzupełnia kartę i ranking.
- **P2** — rzeczywiste feedy partnerskie, produkcyjne konta i płatności, synchronizacja filtrów między urządzeniami, mapa, kolejne miasta, SMS oraz publiczne zobowiązanie dotyczące szybkości alertów. Integracje ofertowe wymagają ustalenia zakresu dostępu i wykorzystania danych z dostawcą.
- V1 obsługuje wyłącznie paczki syntetyczne dołączone do repozytorium. RCN i monitoring portali pozostają poza ścieżką demonstracyjną.

## 3. Target Users

| Użytkownik | Kontekst | Typowa skala w demo |
| --- | --- | --- |
| Osoba szukająca mieszkania, w tym kupujący inwestycyjnie | Chce szybko odfiltrować oferty, zrozumieć różnicę między publikacjami i wracać do nowych wyników. Korzysta z telefonu lub laptopa. | Kilkadziesiąt kart, 1–3 zapisane wyszukiwania |
| Rekruter, lider techniczny lub osoba z agencji | Ocenia jakość przepływu użytkownika, spójność danych i umiejętność wyjaśnienia decyzji architektonicznych. | Jeden scenariusz od startu do alertu, około 3 minut od otwarcia aplikacji |
| Autor lub deweloper uruchamiający repozytorium | Potrzebuje odtworzyć import, awarię oraz ponowienie i porównać wyniki z dokumentacją. | Dwa adaptery, kilka paczek scenariusza, osobny rozszerzony zestaw do testów |

Warszawa i zachowania kupujących są przyjęte na potrzeby demo. Dane nie opisują zachowań klientów agencji ani pokrycia rzeczywistego rynku.

## 4. Jobs to Be Done

| ID | Job | Priority |
| --- | --- | --- |
| JTBD-01 | Kiedy szukam mieszkania w określonym budżecie, chcę przeszukać jeden katalog, żeby szybciej wybrać oferty warte otwarcia. | P0 |
| JTBD-02 | Kiedy lokal widnieje w dwóch źródłach, chcę zobaczyć jedną kartę z obiema cenami, żeby rozumieć różnicę i wybrać publikację. | P0 |
| JTBD-03 | Kiedy muszę regularnie wracać do wyszukiwania, chcę zapisać kryteria, żeby dowiedzieć się o nowym pasującym lokalu. | P0 |
| JTBD-04 | Kiedy przeglądam projekt na GitHubie, chcę odtworzyć import i zobaczyć jego efekt, żeby ocenić działanie produktu na konkretnym przykładzie. | P0 |
| JTBD-05 | Kiedy cena lub dostępność publikacji się zmienia, chcę zobaczyć aktualną ofertę i stan źródła, żeby korzystać z właściwych danych. | P0 |
| JTBD-06 | Kiedy widzę interesujące mieszkanie, chcę ocenić jego cenę względem podobnych lokali, żeby zdecydować, czy poświęcić mu więcej czasu. | P1 |

## 5. Functional Requirements

### Import i normalizacja

| ID | Wymaganie | Kryterium akceptacji |
| --- | --- | --- |
| FR-01 | Go importuje paczki z dwóch stałych źródeł `agency-a` i `agency-b`. A dostarcza JSON z ceną w pełnych PLN, B plik CSV UTF-8 z separatorem średnikowym i ceną w groszach. Oba adaptery nadają rekordom wspólne znaczenie według kontraktu z §8. | Dwa rekordy z różnymi polami, ID i formatem reprezentują ten sam adres i metraż po normalizacji. 690 000 PLN i 67 500 000 gr dają odpowiednio 690 000 i 675 000 PLN w UI. |
| FR-02 | Import wykonuje jawne operacje `upsert` i `withdraw`. `upsert` zawiera pełny bieżący stan publikacji. Dane paczki zapisują się atomowo. Zły format, duplikat ID w tej samej paczce lub brak wymaganego pola kończy próbę czytelnym błędem. | Wadliwa druga linia pliku nie zmienia karty przetwarzanej w poprawnej pierwszej linii. Brak ogłoszenia w paczce nie zmienia jego aktywności. |
| FR-03 | Tożsamość paczki określają sesja demo, źródło i `batch_id`. Tożsamość publikacji określają sesja, źródło i `external_id`. Rewizja rośnie per publikacja. Identyczne ponowienie nie zmienia stanu, starsza rewizja nie nadpisuje nowszej. Ta sama rewizja z inną treścią jest konfliktem. | Dwukrotny import tej samej paczki tworzy jeden logiczny wynik. Przetworzenie rewizji 3 przed 2 zachowuje stan 3. Konflikt w paczce zapisuje błąd bez częściowej aktualizacji katalogu. |

### Deduplikacja i katalog

| ID | Wymaganie | Kryterium akceptacji |
| --- | --- | --- |
| FR-04 | Python automatycznie grupuje rekordy wyłącznie wtedy, gdy oba mają pełny zgodny klucz lokalu oraz zgodną liczbę pokoi i różnicę metrażu do 1,00 m². Klucz tworzą identyfikatory miasta, ulicy, budynku i lokalu. Przed dopisaniem rekordu sprawdza się zgodność z całą grupą. Brak klucza, sprzeczność lub kilku kandydatów pozostawia kartę osobno, z diagnostyką dla demo. | A-101 i B-501 z różnicą powierzchni 0,40 m² trafiają na jedną kartę. B-502 z tym samym budynkiem i metrażem, lecz innym numerem lokalu, zajmuje osobną kartę. Rekord bez numeru lokalu również zostaje osobno. |
| FR-05 | Katalog pokazuje jeden wynik na aktywną kartę. Kwota karty jest najniższą aktywną ceną. Cena i parametry do wyświetlenia oraz filtrowania pochodzą z tej samej publikacji, wybranej po `price_grosz`, a przy remisie po `source_id, external_id`. Karta pokazuje ceny i status każdej publikacji, ostatnią zmianę oraz różnicę najwyższej i najniższej aktywnej ceny, gdy są co najmniej dwie. | Przy cenach 690 000 i 675 000 PLN jeden wiersz pokazuje 675 000 PLN, a karta różnicę 15 000 PLN. Po wycofaniu tańszego rekordu lista pokazuje 690 000 PLN, a karta oznacza wycofaną publikację. Po wycofaniu wszystkich publikacji karta znika z listy i pozostaje dostępna jako archiwalna pod dotychczasowym adresem URL. |
| FR-06 | Lista obsługuje jeden opcjonalny wybór dzielnicy, budżet maksymalny w PLN i dokładną liczbę pokoi. Kryteria łączy AND, budżet jest inkluzywny. Lista sortuje malejąco po pierwszej obserwacji karty z rozstrzyganiem remisów po ID i używa paginacji kursorowej po 20 wyników. | Przy limicie 700 000 PLN i dwóch pokojach karta za dokładnie 700 000 PLN przechodzi, a karta za 700 001 PLN lub z trzema pokojami odpada. Brak wyników zachowuje filtry i pokazuje przycisk ich wyczyszczenia. |

Reguła v1 celowo opiera się na polu dostępnym w danych demonstracyjnych. W prawdziwych feedach brak numeru lokalu lub jednoznacznego identyfikatora może ograniczać liczbę automatycznie wykrytych duplikatów. Klucze i numery lokali są danymi wejściowymi do przetwarzania i pozostają poza publicznym widokiem aplikacji.

### Zapisane wyszukiwania i alerty

| ID | Wymaganie | Kryterium akceptacji |
| --- | --- | --- |
| FR-07 | Użytkownik zapisuje bieżący zestaw filtrów pod nazwą 1–60 znaków. Na sesję przypada maks. 3 wyszukiwania. Można edytować i usuwać zapis. Zapis i edycja wyświetlają od razu pasujące wyniki. Alerty kwalifikują się dla filtrów istniejących w chwili pierwszego utrwalenia nowej karty. | Po odświeżeniu zapis dalej istnieje. Próba dodania czwartego zwraca informację o limicie. Zapis filtra po utworzeniu karty nie tworzy alertu wstecz. |
| FR-08 | W tej samej transakcji, w której powstaje nowa aktywna karta, worker zapisuje alert w skrzynce sesji, jeżeli końcowy stan reprezentatywnej publikacji po zastosowaniu całej paczki spełnia co najmniej jeden zapisany filtr. Powstaje najwyżej jeden alert typu `new_property` na kartę w sesji. Dołączenie kolejnego źródła, zmiana ceny, dezaktywacja i reaktywacja karty nie emitują kolejnego tego typu. | Nowa karta spełnia dwa filtry i daje jeden alert. Bliźniacza publikacja w drugim feedzie aktualizuje kartę bez nowego alertu. Zmiana ceny istniejącej karty poniżej limitu aktualizuje wyniki wyszukiwania, bez alertu. |
| FR-09 | Skrzynka pokazuje odczytane i nieodczytane alerty z nazwami dopasowanych wyszukiwań, ceną w chwili dopasowania i linkiem do aktualnej karty. Przycisk otwarcia wysyła POST z ochroną CSRF, oznacza alert jako przeczytany i przekierowuje na kartę. Licznik odświeża się przez HTMX co 2 s na aktywnej stronie. | Odczyt zmniejsza licznik o jeden. Dwukrotne kliknięcie nie zmniejsza go ponownie. Stary alert do wycofanego lokalu prowadzi do tej samej karty w stanie archiwalnym. |

### Powtarzalne demo

| ID | Wymaganie | Kryterium akceptacji |
| --- | --- | --- |
| FR-10 | Aplikacja startuje z katalogiem bazowym i kolejką zaprogramowanych paczek. Użytkownik wybiera „Importuj następną paczkę”, widzi etap i wynik, po czym może wykonać kolejny krok. Żądanie wskazuje ID widocznego kroku, więc ponowienie poprzedniej akcji nie uruchamia kolejnej paczki. Akcje używają tylko plików dołączonych do repo. Oznaczenie „Dane demonstracyjne” jest widoczne na liście i karcie. | Dwie karty otwarte w przeglądarce w tej samej sesji uruchamiają ten sam krok równocześnie. Powstaje jedno zadanie. Osobna sesja może niezależnie przejść pełny scenariusz od początku. |
| FR-11 | Repo zawiera instrukcję startu, diagram, przebieg demo, opis fixture'ów i polecenie testu end-to-end. Dokumentacja wskazuje, które elementy pracują na danych syntetycznych i jak działa izolacja sesji. | Osoba spoza projektu przechodzi scenariusz z README. Test automatyczny sprawdza dwa adaptery, jedną scaloną kartę, różnicę ceny, dokładnie jeden alert, ponowienie importu i wycofanie publikacji. |

## 6. Non-Functional Requirements

| ID | Wymaganie | Weryfikacja |
| --- | --- | --- |
| NFR-01 | Od przyjęcia poprawnej paczki do zatwierdzenia katalogu i alertów p95 ≤ 3 s w lokalnym demo przy paczkach do 250 rekordów. Widoczność alertu po stronie przeglądarki p95 ≤ 6 s od przyjęcia, dla aktywnej zakładki. | Co najmniej 30 przebiegów po rozgrzaniu środowiska z zapisanym profilem sprzętu, rozmiarem paczki i oddzielnymi czasami bazy oraz UI. |
| NFR-02 | Lista reaguje w p95 ≤ 500 ms po stronie serwera przy 10 000 kart, 20 wynikach na stronę i 5 równoległych sesjach używających filtrów. | Powtarzalny lokalny test obciążenia. README podaje profil sprzętu i wynik. |
| NFR-03 | Kluczowe ekrany działają w szerokości 360–1440 px, z obsługą klawiatury, widocznym fokusem i informacją o stanie niezależną od koloru. Cel dostępności obejmuje kryteria WCAG 2.2 AA odnoszące się do tych ekranów. Katalog i formularze działają też po pełnym odświeżeniu, bez cyklicznej aktualizacji alertów. | Kontrola na 360 i 1440 px, przejście ścieżki klawiaturą, kontrola etykiet, kontrastu i ogłaszania statusu importu przez czytnik ekranu. Test w Chrome i Firefox. [W3C WCAG 2.2](https://www.w3.org/TR/WCAG22/) |
| NFR-04 | Dane sesji utrwala PostgreSQL. Losowy identyfikator sesji mapowany po stronie serwera i przekazywany w ciasteczku `HttpOnly`, `SameSite=Lax` izoluje katalog, zapisane wyszukiwania i alerty. W HTTPS stosuje się również `Secure`. Sesja wygasa po 24 h braku aktywności i podlega sprzątaniu. Formularze zmieniające stan mają ochronę CSRF. | Po restarcie serwera sesja zachowuje stan. Próba odczytu cudzej karty zwraca `404`. Obca sesja nie może markować cudzych alertów ani uruchamiać jej importu. |
| NFR-05 | Przerwanie workera przed końcem transakcji nie powoduje częściowych zapisów. Przejściowy błąd jest ponawiany maksymalnie trzy razy, a zły kontrakt trafia do stanu `failed` od razu. Sesja może ponowić przerwany krok. | Test przerywa worker między podjęciem zadania a zapisem, a po restarcie otrzymuje jeden wynik biznesowy. Import ma ID, stan, znaczniki czasu i kod błędu w logach. |
| NFR-06 | Środowisko uruchamia się poleceniem `docker compose up --build` po sklonowaniu repo. Pierwszy start nie wymaga tokenów, dodatkowych danych ani kont dostawców. | Test z pustym wolumenem uruchamia bazę, migracje, Go i worker Python, a następnie otwiera scenariusz pod udokumentowanym lokalnym adresem. [Docker Compose](https://docs.docker.com/reference/cli/docker/compose/up/) |

## 7. User Flows

### Przepływ 1. Sprawdzenie duplikatu i cen

1. Użytkownik wchodzi do katalogu startowego i otwiera kartę A-101 za 690 000 PLN.
2. Uruchamia import pierwszej paczki, w której jest B-501. Karta zachowuje identyfikator i uzyskuje drugie źródło.
3. Użytkownik widzi cenę 675 000 PLN na liście i różnicę 15 000 PLN na karcie. Obok w katalogu jest B-502, inny lokal w tym samym budynku.
4. Gdy dane drugiego źródła nie dają pewnego dopasowania, użytkownik widzi osobną kartę. W panelu wyników importu dostępna jest przyczyna, np. brak klucza lub sprzeczność parametrów.

### Przepływ 2. Zapis filtra i odbiór alertu

1. Użytkownik filtruje katalog po Woli, dwóch pokojach i budżecie do 700 000 PLN. Zapisuje filtr „Wola do 700 tys.”.
2. Uruchamia paczkę A z nowym lokalem A-201, który spełnia filtr, i A-202, którego cena wynosi 700 001 PLN.
3. W skrzynce pojawia się jeden nowy alert. Użytkownik otwiera go i przechodzi do karty A-201.
4. Jeśli zapisał drugi pasujący filtr, nadal widzi jeden alert. Jeśli zapisał filtr po imporcie, widzi pasujący lokal na liście.

### Przepływ 3. Zmiana ceny, wycofanie i odzyskanie importu

1. Użytkownik uruchamia paczkę z aktualizacją B-501 z 675 000 na 665 000 PLN. Ta sama karta pokazuje nową cenę i czas zmiany.
2. Kolejna paczka wycofuje B-501. Karta wraca do ceny A-101, a publikacja B-501 otrzymuje status „Wycofana”.
3. Kolejna paczka wycofuje A-101. Karta znika z aktywnego katalogu. Otwarta wcześniej karta po odświeżeniu pokazuje stan archiwalny.
4. Jeśli import zostanie przerwany, użytkownik widzi status i może ponowić ten sam krok. Dane poprzedniej zatwierdzonej paczki pozostają dostępne.

## 8. Design and Technical Constraints

### Interfejs i stos

Go obsługuje serwer HTTP, renderowanie szablonów HTML, import JSON/CSV i tworzenie zadań. Widoki HTMX i Tailwind zawierają katalog, kartę, formularz zapisanych wyszukiwań, skrzynkę alertów i kontrolkę importu. Wspólne komponenty to pola filtrów, wiersze źródeł i komunikaty stanów. Wariant na telefon pokazuje karty w jednej kolumnie. Testowalna wersja v1 działa lokalnie, a GitHub prezentuje instrukcję i zapis scenariusza.

Python przetwarza znormalizowaną paczkę i zapisuje wyniki do PostgreSQL. Dla skali demonstracyjnej PostgreSQL pełni również rolę trwałej kolejki. Redis Streams, PostGIS i pgvector można rozważyć po wystąpieniu potrzeb uzasadniających osobny transport zdarzeń, zapytania przestrzenne lub dopasowanie wektorowe.

```text
JSON A ─┐
        ├── Go / adaptery ── import_batches + batch_items w PostgreSQL
CSV B ──┘                              │
                                       ▼
                            Python / konsument zadań
                                       │
              jedna transakcja: publikacje, karty, zapis alertów
                                       │
                                       ▼
                        Go / HTML + HTMX → przeglądarka
```

### Kontrakt źródeł i reguły zapisu

| Pole wspólne | Kontrakt |
| --- | --- |
| `source_id, batch_id, external_id, revision, op` | Wymagane dla każdej obserwacji. ID źródła i paczki pochodzą ze scenariusza. Dodatnia rewizja całkowita, operacja `upsert` albo `withdraw`. |
| `district_code, price_grosz, area_cm2, rooms` | Wymagane dla `upsert`. Zamknięty słownik warszawskich dzielnic, dodatnia kwota PLN w groszach, powierzchnia w cm² z dokładnością wejściową do 0,01 m², liczba pokoi od 1 do 20. Filtr budżetu przyjmuje dodatnią kwotę całkowitą w PLN. |
| `city_id, street_code, building_id, unit_id` | Warszawa jest stałą v1. Pozostałe pola są opcjonalne. Adapter mapuje aliasy ulic i adresów na wartości z tego samego słownika syntetycznego. Brak pełnego klucza wstrzymuje auto-merge. |
| `source_updated_at, observed_at` | Pierwsze pole jest opcjonalne i pochodzi ze źródła. Drugie jest nadawane przez Go. Kolejność zmian ustala `revision`. Czasy przechowuje się w UTC i prezentuje lokalnie. |

W demo link źródłowy prowadzi do lokalnego podglądu przykładowej publikacji. Długość identyfikatorów wynosi maks. 80 znaków. Rozmiar dołączonej paczki ograniczamy do 1 MiB i 250 rekordów. Utrzymujemy dodatnie liczby całkowite dla ceny i powierzchni, a różnicę metrażu 1,00 m² zapisujemy w regule jako 10 000 cm².

Przy pierwszej obserwacji publikacji worker znajduje kandydatów, wybiera jedno trafienie spełniające FR-04 albo tworzy osobną kartę. Kolejne rewizje utrzymują przypisanie publikacji. Zmiana klucza lokalu albo parametrów sprzeczna z istniejącą grupą kończy import kodem konfliktu tożsamości. W v1 poprawkę do błędnych danych grupy wykonuje się przez poprawioną paczkę scenariusza, z jawnie zmienionym ID publikacji i wycofaniem błędnej.

Worker pobiera gotowe zadanie przy użyciu `FOR UPDATE SKIP LOCKED`, zapisuje dzierżawę i rezerwuje przetwarzanie najwyżej jednej paczki na sesję. Podczas transakcji domenowej weryfikuje token dzierżawy, serializuje modyfikacje danej sesji i potwierdza zapis jako `completed`. Wygasła dzierżawa pozwala podjąć zadanie ponownie. Filtr zapisany i zatwierdzony przed blokadą transakcji importu może dostać alert. Zapis filtra czekający za importem dotyczy kolejnych kart. [PostgreSQL SELECT](https://www.postgresql.org/docs/current/sql-select.html)

### Model danych

| Tabela | Odpowiedzialność i klucze |
| --- | --- |
| `demo_sessions` | ID, hash tokenu sesji, czas ostatniej aktywności, indeks następnego kroku demo, przesuwany w tej samej transakcji co zatwierdzenie paczki. |
| `import_batches`, `batch_items` | Stan zadania, hash paczki, próby, dzierżawa i treść znormalizowanych obserwacji. Unikalne `(session_id, source_id, batch_id)` i `(batch_id_fk, external_id)`. |
| `canonical_properties` | ID karty, właściciel sesji, czas pierwszej obserwacji, stan, ID reprezentującej publikacji i indeks wyszukiwania po polach aktualnej reprezentacji. |
| `listings` | Utrwalona publikacja, FK do karty, pola wspólnego modelu, aktywność, ostatnia zaakceptowana rewizja i hash treści. Unikalne `(session_id, source_id, external_id)`. Wycofanie nierozpoznanego ID zachowuje rewizję w nieaktywnej publikacji bez powiązania z kartą. |
| `price_history` | Zapis pierwszej i każdej zmienionej ceny z kluczem `(listing_id, revision)`. Udostępnia podstawę do ostatniej zmiany na karcie i przyszłego wykresu. |
| `saved_searches`, `notifications` | Filtry i wynik dopasowania w obrębie sesji. Alert przechowuje migawkę nazwy filtra i ceny, stan odczytu oraz FK do karty. Unikalne `(session_id, property_id, event_type)`. |

Klucze między encjami sesji wymuszają, że obie strony relacji należą do tej samej sesji. Wersje paczek bazowych są przypięte do wersji demo. Katalog bazowy tworzy się bez alertów, przed zapisem pierwszego wyszukiwania.

### Kolejność realizacji i dane do odbioru

| Etap | Dane i sprawdzalny rezultat |
| --- | --- |
| 1. Import i wspólna lista | Bazowy A-101 na Woli ma 2 pokoje, 50 m² i kosztuje 690 000 PLN. Pierwsza paczka B dodaje B-501 za 675 000 PLN z tym samym kluczem i 50,40 m² oraz B-502 za 710 000 PLN z innym numerem lokalu. |
| 2. Jedna karta z wieloma źródłami | A-101 i B-501 tworzą jedną kartę z różnicą 15 000 PLN. B-502 pozostaje osobno. Dodatkowe fixture'y pokrywają brak klucza i sprzeczny metraż. |
| 3. Zapisane wyszukiwania i alert | W drugiej paczce A-201 na Woli ma 2 pokoje, 48 m², kosztuje 680 000 PLN i daje alert po zapisaniu filtra z §7. A-202 za 700 001 PLN odpada. Bazowy katalog i pierwszy import mogą poprzedzić zapis filtra. |
| 4. Aktualizacje i odbiór repozytorium | Paczki trzecia do piątej wykonują obniżkę B-501, jego wycofanie i wycofanie A-101. Test sprawdza aktualizację tej samej karty, archiwizację i brak alertów dla zmian. |

## 9. Edge Cases and Error Handling

| Scenario | Expected Behavior |
| --- | --- |
| Ta sama paczka zostaje kliknięta dwukrotnie | Interfejs pokazuje stan wspólnego zadania. Ten sam identyfikator paczki z innym hashem zwraca konflikt. |
| Plik ma zły format albo niepoprawną cenę | Cała paczka otrzymuje stan błędu z numerem rekordu i polem błędu. Stan katalogu i skrzynki pozostaje zgodny z ostatnią udaną paczką. |
| Ostatnia rewizja to wycofanie, a potem przychodzi starsza publikacja | Karta pozostaje nieaktywna. Przy wycofaniu przed pierwszą obserwacją starszy `upsert` również jest pomijany. |
| Dwa mieszkania w jednym budynku mają te same pokoje, metraż i ceny | Grupowanie wymaga pełnego zgodnego klucza. Przy brakach w danych pozostają osobnymi kartami z możliwością analizy w diagnostyce. |
| Każdy z dwóch filtrów pasuje do tej samej nowej karty | Skrzynka zawiera jeden alert z nazwami dopasowanych filtrów. |
| Znika najtańsza publikacja podczas przeglądania karty | Po odświeżeniu widać nową cenę reprezentatywną i wycofane źródło. Otwarty wcześniej alert zachowuje cenę z chwili dopasowania. |
| Katalog nie ma pasujących wyników lub skrzynka jest pusta | Lista zachowuje filtry, wyjaśnia brak wyników i pozwala je wyczyścić. Skrzynka kieruje do zapisywania wyszukiwań. |
| Ginie odpowiedź HTTP po zgłoszeniu importu | Odświeżenie odczytuje trwały stan zadania. Ponowienie żądania dla tej samej paczki nie tworzy drugiego importu. |
| Sesja wygasa w trakcie prezentacji | Interfejs komunikuje wygaśnięcie i pozwala rozpocząć od danych bazowych w nowej sesji. |

## 10. Success Metrics

| Miernik | Kryterium odbioru wersji portfolio |
| --- | --- |
| Odtwarzalność | Scenariusz bazowy przechodzi od pustego wolumenu i daje te same ceny, liczby źródeł i alertów w trzech niezależnych przebiegach. |
| Poprawność integracji | Test akceptacyjny kończy się jedną kartą dla A-101/B-501, osobną kartą dla B-502, jednym alertem dla A-201 i brakiem alertu dla A-202. Testy zawierają powtórzony import, starszą rewizję i wycofanie. |
| Bezpieczeństwo grupowania | Zero błędnych scaleń na zestawie negatywnym fixture'ów. Wynik dotyczy danych syntetycznych i jest raportowany z liczbą przypadków. |
| Przejście ścieżki | Co najmniej 2 z 3 osób niewdrażających projektu wykonują scenariusz z instrukcją README w maks. 3 min od otwarcia aplikacji. Jeśli próba pozostaje do wykonania, repo podaje jej status. |
| Wydajność | Cele NFR-01 i NFR-02 osiągnięte na udokumentowanym profilu lokalnym. |

Wskaźniki portfolio mierzą działanie i zrozumiałość demo. Popyt, konwersja płatna i zdolność pozyskania rzeczywistych danych podlegają odrębnej walidacji biznesowej.

## 11. Open Questions

1. **Nazwa publiczna.** „Agregator Nieruchomości” jest nazwą roboczą pliku i demo. Ew. zmiana nazwy przed publikacją wpływa na README i tytuł aplikacji.
2. **Sposób publikacji.** Czy repo i nagranie scenariusza wystarczą do prezentacji, czy warto później uruchomić publiczną wersję? Przed wdrożeniem publicznym trzeba ustalić limity tworzenia sesji, zasobów i czas retencji.
3. **Pierwsza funkcja po v1.** Historia cen, zewnętrzny alert i porównanie cen z rynkiem mają osobne zależności. Wybór można podjąć po obejrzeniu gotowego scenariusza i ustaleniu, którą umiejętność ma pokazać kolejna iteracja.
4. **Warunek podłączenia realnych źródeł.** Przed rozszerzeniem zakresu potrzebne będą przykładowe eksporty i potwierdzenie praw do udostępniania. Na ich podstawie należy sprawdzić dostępność kluczy lokalu, pokrycie i dozwolone pola.
