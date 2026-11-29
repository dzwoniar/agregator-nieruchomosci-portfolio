# PRD agregatora ofert nieruchomości i alertów inwestycyjnych

**Wersja 1.0 · 28 listopada 2026 · Pilotaż w Warszawie**

Produkt monitoruje uprawnione źródła ofert sprzedaży mieszkań, pokazuje jeden wynik dla jednego lokalu, porównuje jego cenę ofertową z cenami podobnych lokali i powiadamia subskrybenta o dopasowaniu. Pierwszy płatny plan jest skierowany do osób, które regularnie szukają mieszkań inwestycyjnych. Cel pilota to potwierdzenie, że szybki i trafny alert prowadzi do otwarcia oferty oraz uzasadnia miesięczną opłatę.

**Założenia do walidacji.** Warszawa, mieszkania na sprzedaż z rynku wtórnego, PLN, co najmniej dwa źródła z uzgodnionym dostępem, Free i Pro. Ceny planów, limity, progi jakości i cele biznesowe poniżej są wartościami startowymi. Testy integracyjne można prowadzić na danych syntetycznych przed pozyskaniem dostępu do produkcyjnych źródeł.

## 1. Wizja produktu i propozycja wartości

Oferty są rozproszone pomiędzy portalami, a publikacja i dostarczenie powiadomienia mają różne znaczniki czasu. To samo mieszkanie potrafi pojawić się u kilku pośredników z inną ceną, zdjęciami i opisem. Kupujący traci czas na powtórną ocenę tego samego lokalu i ręczne porównania. Przewagę agregatora mają dać trzy informacje w jednej karcie: najtańsza porównywalna aktywna publikacja, lista pozostałych źródeł oraz wyjaśnienie, względem jakiej próby oferta jest tańsza.

| Persona | Zadanie | Wartość produktu |
| --- | --- | --- |
| Flipper · główna persona | Jak najszybciej ocenić nową ofertę i przejść do kontaktu | Telegram, cena/m², bliskość lokalizacji, źródłowy link |
| Inwestor indywidualny | Monitorować kilka wybranych obszarów przy określonym budżecie | Zapisane kryteria, porównywalne oferty, historia zmian cen |
| Kupujący na własny użytek | Ograniczyć liczbę powtórzeń i kontrolować budżet | Dzielnica lub obszar na mapie, pokoje, jeden lokal na liście |
| Agent nieruchomości | Śledzić lokalną podaż i różnice między publikacjami | Lista wielu źródeł i rozróżnienie cen konkretnych ogłoszeń |

## 2. MVP i roadmapa

| Priorytet | Zakres | Warunek przejścia |
| --- | --- | --- |
| Must-Have · MVP | Dwa źródła, Warszawa, rynek wtórny, normalizacja, deduplikacja, scoring ofertowy, konto, zapisane filtry dzielnicowe i wielokąty, lista, karta i historia, Telegram i e-mail, cisza nocna i limity, Free i płatny Pro, panel stanu źródeł i korekt klastrów | Kryteria akceptacji oraz bramki z §6 i §7 |
| Should-Have · V2 | SMS jako płatny dodatek, alert o spadku ceny z osobnym typem zdarzenia, dodatkowe miasta i źródła, lista obserwowanych, bogatsza segmentacja według stanu i typu budynku | Dodatnia marża SMS po kosztach operatora, sprawdzona jakość danych per miasto, stabilne KPI pilota |
| Could-Have · V3 | Dane transakcyjne pozyskane na odpowiednich warunkach, model wartości i przedział niepewności, analiza rentowności z kosztami użytkownika, konta zespołowe, API dla partnerów | Prawa do danych, niezależna walidacja modelu, potwierdzony popyt B2B |

MVP obejmuje cenę ofertową i jej pozycję względem próby. Koszt remontu, rentowność, finansowanie i ceny transakcyjne wymagają osobnych danych i modeli. Zakres MVP ogranicza się do sprzedaży mieszkań wtórnych.

## 3. Wymagania funkcjonalne i kryteria akceptacji

### 3.1 Konto i zapisane wyszukiwania

**FR-01.** Jako użytkownik chcę utworzyć konto, zweryfikować e-mail, odzyskać dostęp i usunąć konto. Go obsługuje hasła z Argon2id, bezpieczne ciasteczka sesyjne i unieważnianie sesji. Logowanie i reset mają limity prób i identyczne komunikaty dla istniejących i nieistniejących kont. Tokeny weryfikacji i resetu są jednorazowe i wygasają odpowiednio po 24 h i 30 min. Usunięcie konta zatrzymuje alerty i unieważnia sesje przy zatwierdzeniu operacji. Dane użytkowe są usuwane w ciągu 30 dni, z osobnym harmonogramem dla obowiązków księgowych i rotacji kopii.

**FR-02.** Jako kupujący chcę zapisać wyszukiwanie obejmujące miasto, dzielnice albo wielokąt, maksymalną cenę i cenę/m², zakres liczby pokoi oraz opcjonalny minimalny rabat względem poziomu odniesienia. W MVP pole miasta przyjmuje Warszawę. Wyszukiwanie bez dzielnicy i wielokąta obejmuje całe miasto. Alternatywy dzielnicowe łączy OR, a kryteria różnych pól łączy AND. Kwoty i progi są inkluzywne. Brak wartości w ofercie wyklucza ją tylko przy aktywnym kryterium wymagającym tej wartości. Puste pole progu okazji dopuszcza oferty bez scoringu. Filtr okazji przyjmuje 0–50%, a domyślna wartość po jego włączeniu wynosi 15%. Nazwy miast i dzielnic mają identyfikatory słownikowe.

| ID | Kryterium akceptacji |
| --- | --- |
| AC-01 | Konto bez zweryfikowanego e-maila nie aktywuje alertów. Zużyty lub wygasły link resetu nie zmienia hasła. Próba odczytu albo zmiany cudzego wyszukiwania kończy się `404`. |
| AC-02 | Dla filtrów `≤ 700 000 PLN`, `≤ 14 000 PLN/m²`, 2–3 pokoje i `≥ 15%` rabatu oferta za 700 000 PLN, 50 m², 2 pokoje i z rabatem dokładnie 15% przechodzi. Oferta z nieznaną liczbą pokoi albo rabatem 14,99% odpada. Decyzja używa liczb bez zaokrąglenia prezentacyjnego. |
| AC-03 | Wielokąt obejmuje granicę obszaru. Surowy punkt źródłowy może służyć do dopasowania przy zaakceptowanej dokładności ≤ 75 m. Przy centoidzie dzielnicy działa wyłącznie filtr dzielnicowy lub miejski. Niepoprawna geometria, obszar poza miastem lub >100 wierzchołków zwraca `422`. [PostGIS ST_Covers](https://postgis.net/docs/ST_Covers.html) |
| AC-04 | Włączenie nowego filtra nie uruchamia alertów dla istniejących ofert. Podgląd od razu pokazuje pasujące aktywne rekordy. Edycja filtra wpływa na kolejne decyzje i powoduje ponowną walidację alertów już oczekujących. |

### 3.2 Powiadomienia

**FR-03.** Jako inwestor chcę włączyć Telegram i e-mail per wyszukiwanie. E-mail to zweryfikowany adres konta. Telegram łączy prywatny czat z kontem przez jednorazowy token ważny 10 min, przekazany przez `/start`. Linkowanie wymaga potwierdzenia w aktywnej sesji konta. Przycisk „Wyślij test” sprawdza kanał bez zużycia limitu alertów. Wiadomość podaje dzielnicę, cenę, powierzchnię, cenę/m², rabat z poziomem odniesienia, jeśli dostępny, i link do karty. W V2 SMS wymaga zweryfikowania numeru E.164 kodem jednorazowym. Jeden SMS zawiera podstawowe parametry i krótki link w domenie produktu. [Telegram Bot API](https://core.telegram.org/bots/api)

**FR-04.** Alert `NEW_LISTING` powstaje po pierwszym zaakceptowanym zdarzeniu dla aktywnego cyklu sprzedaży lokalu. Kolejne źródło i zmiana ceny aktualizują kartę. W MVP nie tworzą kolejnego alertu. Nowy cykl zaczyna się po co najmniej 30 dniach ciągłej, potwierdzonej nieaktywności we wszystkich uprawnionych źródłach. Brak danych podczas awarii źródła nie potwierdza nieaktywności.

**FR-05.** Użytkownik może włączyć ciszę nocną, domyślnie wyłączoną, z proponowanymi godzinami `22:00–07:00` w `Europe/Warsaw`. Początek jest inkluzywny, koniec ekskluzywny. Harmonogram oblicza lokalną porę z bazy IANA, również przy zmianie czasu. Gdy skonfigurowana pora końca nie istnieje, system wznawia wysyłkę w pierwszej dostępnej minucie. Przy dwukrotnym wystąpieniu końca ciszy wybiera późniejsze. Równe godziny są niepoprawne. Alert wygasa po 12 h od pierwszej obserwacji. W chwili wysyłki system sprawdza aktywność lokalu, aktualne filtry, kanał, plan i limit. Kolejka wysyła od najstarszego `ready_at`, z tie-breakerem po ID, w ramach limitów użytkownika i dostawcy.

| ID | Kryterium akceptacji |
| --- | --- |
| AC-05 | Trzy filtry tego samego konta dopasowują ten sam lokal. Przy dwóch kanałach powstaje jedna decyzja użytkownik–lokal–cykl, najwyżej jedna dostawa na kanał i jedno obciążenie limitu. Powtórne zdarzenie Redis i restart konsumenta nie zwiększają tych liczników. |
| AC-06 | Dopasowanie Pro o 23:10 i cisza do 07:00 skutkują wysyłką po 07:00, gdy oferta nadal spełnia warunki. Oferta zdjęta o 06:45 otrzymuje stan `suppressed` z kodem `listing_inactive`. |
| AC-07 | Gdy wyczerpie się dzienny limit, decyzja czeka do następnej lokalnej doby. Po upływie 12 h przechodzi w `expired`. Aplikacja podaje użytkownikowi powód odroczenia. Scenariusz obejmuje przejścia czasu letniego i zimowego. |
| AC-08 | Kanał odpięty przed realizacją jest pomijany. Przy odpowiedzi `429` klient respektuje termin ponowienia. Trwały błąd zgłoszony przez dostawcę aktualizuje stan kanału i wskazuje użytkownikowi sposób ponownego połączenia. |

### 3.3 Lista i karta nieruchomości

**FR-06.** Na liście jest jeden wiersz na aktywny lokal. Karta zawiera cenę, powierzchnię i cenę/m² pochodzące z tego samego rekordu źródłowego, dzielnicę, czas ostatniego potwierdzenia, poziom odniesienia i wersję oceny, linki do aktywnych źródeł wraz z cenami oraz historię cen per źródło. Interfejs odróżnia obniżkę w jednym ogłoszeniu od zmiany najtańszego źródła. Dopuszcza się widok archiwalny w granicach retencji i praw do danych. Lista obsługuje sortowanie po nowości i rabacie, wartości bez oceny na końcu rankingu, paginację kursorową i podstawową obsługę bez JavaScriptu poza edytorem mapy.

**AC-09.** Lokal z aktywnymi publikacjami za 640 000 PLN i 665 000 PLN zajmuje jeden wiersz i ma dwa linki. Po wycofaniu pierwszej publikacji cena karty zmienia się na 665 000 PLN. Historia pierwszego źródła zachowuje ostatnią cenę, a karta pokazuje zmianę źródła. Przy niedostatecznej próbie karta podaje „Brak wiarygodnego porównania”.

### 3.4 Subskrypcje

| Uprawnienie | Free | Pro |
| --- | --- | --- |
| Cena | 0 PLN | Hipoteza 79 PLN brutto miesięcznie |
| Zapisane aktywne wyszukiwania | 1 | 10 |
| Lista i karta | Bieżące dane | Bieżące dane |
| Najwcześniejsza wysyłka | 30 min od `matched_at` | Od `matched_at` |
| Kanały MVP | Jeden z Telegram lub e-mail | Telegram i e-mail |
| Dzienny limit różnych okazji | 10 | 100 |

**FR-07.** Użytkownik kupuje Pro przez Stripe Checkout i zarządza subskrypcją przez portal klienta. Go wylicza uprawnienia po odczytaniu stanu subskrypcji i opłaconego okresu. Udany powrót z formularza płatności wyświetla stan oczekiwania do chwili potwierdzenia. Zweryfikowany webhook zapisuje zdarzenie w PostgreSQL przed `2xx`. Konsument odczytuje aktualny stan u operatora, serializuje synchronizację per klient i aktualizuje `paid_until` oraz wersję uprawnień. Idempotencję zapewnia unikalny identyfikator zdarzenia dostawcy. Codzienna rekonsyliacja wychwytuje brakujące zdarzenia. [Dokumentacja webhooków Stripe](https://docs.stripe.com/webhooks)

**FR-08.** Standardowe anulowanie kończy Pro po opłaconym okresie. Nieopłacone odnowienie nie wydłuża dostępu. Refundacja lub spór zawieszają odpowiednie uprawnienie po potwierdzeniu przez operatora. Przy downgrade pozostaje aktywne najstarsze włączone wyszukiwanie, a pozostałe przechodzą w `paused_by_plan`. Dla kanałów pierwszeństwo ma preferencja Free ustawiona w koncie, domyślnie e-mail. Ponowny zakup przywraca możliwość ręcznej aktywacji. Podczas przetwarzania kolejki ostateczny plan jest sprawdzany tuż przed zleceniem wysyłki. Upgrade może przyspieszyć oczekujący alert, downgrade przywraca minimum 30 min od `matched_at`.

**AC-10.** Webhook otrzymany dwa razy i zdarzenia dostarczone w odwrotnej kolejności prowadzą do tego samego stanu co rekonsyliacja z operatorem. Testy obejmują zakup, nieudaną płatność, anulowanie pod koniec okresu, zwrot i downgrade podczas oczekiwania alertu. Ekran zakupu pokazuje cenę, okres rozliczenia, automatyczne odnowienie i sposób anulowania.

## 4. Architektura i przepływ danych

```text
Uprawnione źródło
   │ webhook / feed / polling
   ▼
Go ingest ── transakcja PG ──► obserwacja + outbox
                                  │ relay → Redis Streams
                                  ▼
Python ── normalizacja → deduplikacja → scoring
   │ transakcja PG
   ▼
Lokal, źródła, historia, score + outbox
                                  │ relay → Redis Streams
                                  ▼
Go matcher ── transakcja PG ──► decyzja + dostawy
                                  │ plan, cisza, limity, retry
                                  ▼
Go dispatcher ────────────► Telegram / e-mail / SMS w V2

Go web (HTML + HTMX + Tailwind) ◄── PostgreSQL
Python statistics ────────────────► migawki cen w PostgreSQL
```

### 4.1 Cykl życia ogłoszenia

1. **Pobranie.** Go uruchamia ograniczoną pulę goroutines na źródło i rezerwuje osobną pojemność dla nowych ogłoszeń. Preferencja integracji to webhook, feed przyrostowy, a następnie uzgodnione pobieranie HTML. Colly obsługuje dozwolone strony statyczne, chromedp strony wymagające renderowania. Reguły walidacji adaptera obejmują wersję schematu, maksymalny rozmiar, typ treści, dozwolone hosty oraz limit czasu. Adapter zapisuje `source_published_at` z oznaczeniem wiarygodności, `first_seen_at` po odebraniu wiadomości lub odpowiedzi i `received_at` przy utrwaleniu obserwacji. Zapis obserwacji i wpisu outbox jest atomowy. Kursor źródła przesuwa się po utrwaleniu całej strony lub paczki. Webhook otrzymuje `2xx` po zapisie.
2. **Emisja.** Worker Go publikuje `listing.observed.v1` do `listing:observed:v1`. Zdarzenie zawiera `event_id`, `schema_version`, `occurred_at`, `trace_id`, `source_id`, `observation_id`, `source_revision` i `ingest_mode` (`live`, `backfill`, `reconcile`). Redis przenosi identyfikatory, PostgreSQL przechowuje payload dopuszczonych pól. Umowny `source_event_id` jest preferowany jako klucz obserwacji. Gdy źródło go nie daje, stabilną tożsamość ponowienia tworzą ID trwałego zadania pobrania i ID rekordu w odpowiedzi. Hash znormalizowanych pól wykrywa identyczną treść kolejnych obserwacji. Powrót do wcześniejszej ceny pozostaje odrębną zmianą. Bez wiarygodnej rewizji źródła adapter serializuje pobieranie danego obiektu i używa monotonicznej rewizji nadanej przy zapisie obserwacji.
3. **Przetwarzanie.** Python czyta przez `XREADGROUP`, waliduje i normalizuje jednostki, mapuje dzielnicę, liczy dozwolone cechy i wybiera klaster. W jednej transakcji zapisuje aktualną wersję rekordu, przypisanie do lokalu, zmianę ceny, wynik scoringu, wpis inbox oraz ewentualny `property.alert_candidate.v1`. Porównanie rewizji odrzuca starsze aktualizacje i wycofania. Idempotentne ponowienie może dokończyć ACK po odczytaniu tabeli inbox. Backfill, rekonsyliacja i korekty klastrów nie emitują `NEW_LISTING`. Pobranie `live` opóźnione o > 10 min względem wiarygodnej publikacji trafia do katalogu jako historyczne. Dla źródła bez takiego znacznika adapter dopuszcza alerty tylko z uzgodnionego przyrostowego strumienia lub zweryfikowanego okna bieżących wpisów. [Redis Streams](https://redis.io/docs/latest/develop/data-types/stream/)
4. **Dopasowanie.** Go przetwarza `property.alert_candidate.v1` z `property:candidate:v1`. Sprawdza indeksy po mieście, dzielnicy i ograniczeniach liczbowych, a następnie dokładny warunek PostGIS i pozostałe filtry. Dla filtrów i kanałów powstałych przed zdarzeniem utrwala zgodność z migawką oferty ze zdarzenia oraz identyfikatory dopasowanych wyszukiwań. Przy dużym fan-out zapisuje w jednej transakcji partycje według zakresów ID kont. Każda ma trwały kursor i zapisuje partie po maks. 500 decyzji. Nowe filtry utworzone po zdarzeniu pozostają poza dopasowaniem. Aktualizacje uprawnień, usunięcia kont i wyłączenia filtrów są uwzględniane podczas realizacji. Kandydat ma wspólne `alert_group_id` dla cyklu sprzedaży, niezależne od identyfikatorów publikacji.
5. **Wysyłka.** Go pobiera należne dostawy przez `FOR UPDATE SKIP LOCKED` i ustawia dzierżawę w krótkiej transakcji. Każdy zapis wyniku sprawdza token dzierżawy. Osobna atomowa rezerwacja quota per decyzja blokuje równoległe przekroczenie limitu konta. Dzień obciążenia ustala pierwsza próba faktycznego zlecenia dostawy. Rezerwację zwalnia się, gdy wszystkie dostawy są ostatecznie odrzucone i żadna próba nie ma wyniku `unknown`. Dispatcher wywołuje dostawcę poza transakcją. Zapisuje czas potwierdzenia, identyfikator wiadomości, klasyfikację błędu i czas kolejnej próby. Webhook dostawcy może osobno ustawić `delivered_at`, jeśli kanał raportuje doręczenie. [PostgreSQL SELECT](https://www.postgresql.org/docs/current/sql-select.html)
6. **Zniknięcie.** Wskazany w umowie komunikat o wycofaniu lub potwierdzony status rekordu zamyka źródło. Dla źródeł listowych brak w trzech kolejnych poprawnych pełnych przebiegach rozłożonych na co najmniej 24 h oznacza nieaktywność. Przebieg jest poprawny tylko po odczycie wszystkich stron i przejściu kontroli jakości adaptera. Awaria lub niepełny wynik nadaje stan `stale` po upływie okna świeżości źródła. Gdy wszystkie źródła są `stale` albo nieaktywne, karta traci status aktywnej, a oczekujące alerty zostają wstrzymane do potwierdzenia lub wygaśnięcia. Zegar 30 dni rusza wyłącznie po potwierdzeniu nieaktywności wszystkich źródeł.

### 4.2 Niezawodność i odtwarzanie

| Stan dostawy | Warunek przejścia |
| --- | --- |
| `pending` lub `deferred` → `leased` | Minął `ready_at` i nie ma aktywnej dzierżawy. Rewalidacja uprawnień odbywa się przed rozpoczęciem próby. |
| `leased` → `accepted` | Dostawca potwierdził przyjęcie. Kolejne odpowiedzi pozostają idempotentne. |
| `accepted` → `delivered` lub `delivery_failed` | Dostawca przekazał wiarygodny status końcowy dla tego identyfikatora wiadomości. Brak raportu doręczenia pozostawia `accepted`. |
| `leased` → `retry_wait`, `failed` lub `unknown` | Pewny błąd przejściowy z dostępnym budżetem prób, błąd trwały lub wyczerpane próby albo nieznany wynik bez bezpiecznej możliwości ponowienia. |
| `pending`, `deferred`, `retry_wait` lub `leased` przed zleceniem → `suppressed` lub `expired` | Ostateczna rewalidacja albo przekroczenie `expires_at`. Worker sprząta także rekordy odroczone dalej niż `expires_at`. Przy `stale` pozostawia dostawę odroczoną do ponownej kontroli lub wygaśnięcia. |

- Outbox ma trwałe `event_id`, termin kolejnej emisji i stan potwierdzenia przez odbiorcę. Relay rezerwuje wpisy partiami i publikuje do Redis. Konsument oznacza wykonanie w inbox i potwierdza wpis outbox wraz z zapisem wyniku w PostgreSQL. `XACK` następuje po commit. Rekonsyliacja ponawia emisję wpisów bez potwierdzenia po 2 min, także po przywróceniu Redis. Usuwanie wpisów strumienia uwzględnia pending i dostępność trwałego payloadu. Duplikaty transportowe są oczekiwane. [Redis Streams](https://redis.io/docs/latest/develop/data-types/stream/)
- Konsument odzyskuje porzucone wiadomości przez `XAUTOCLAIM` po 60 s bezczynności. Przetwarzanie pojedynczej wiadomości ma budżet 20 s. Błędy przejściowe trafiają do trwałego harmonogramu ponowień z jitterem do pięciu prób. Walidacja lub wyczerpanie prób zapisują stan awarii i referencję do DLQ przed ACK. Po naprawie operator może wznowić przetwarzanie pod tym samym ID i z kontrolą dostępu. Operacja jest audytowana. [Redis XAUTOCLAIM](https://redis.io/docs/latest/commands/xautoclaim/)
- Ponowienia dostaw po pewnym błędzie przejściowym następują po 2, 10 i 60 s, z uwzględnieniem czasu podanego przez dostawcę i terminu ważności. Gdy dostawca obsługuje idempotencję, wszystkie próby używają identycznego klucza. Przy utracie odpowiedzi i braku idempotencji lub możliwości potwierdzenia statusu kanał oznacza próbę `unknown` i wstrzymuje automatyczne ponawianie. Awaria procesu po rozpoczęciu próby wywołania jest traktowana tak samo. Wskaźnik `unknown` obejmuje to ograniczenie gwarancji wysyłki.

### 4.3 Dostęp do źródeł, limity i zmiany HTML

Rejestr źródeł zawiera podstawę dostępu, dozwolone endpointy i pola, uprawnienia do zdjęć i opisów, limity ruchu, zasady retencji, wiarygodność znaczników czasu, dopuszczalną częstotliwość wywołań, właściciela operacyjnego i przełącznik zatrzymania. Otodom, OLX i Nieruchomosci-online.pl są kandydatami do rozmów. Otodom opisuje integrację API do eksportu ofert przez CRM. Dostęp do odczytu i komercyjnej agregacji wymaga osobnych ustaleń. Feed partnerski od kilku biur może zapewnić drugi niezależny zestaw danych. [Otodom o integracji API](https://www.otodom.pl/wiadomosci/api-klucz-do-eksportu-danych-na-otodom/)

- Każde źródło ma wspólny limit żądań dla wszystkich replik, ograniczenie współbieżności i harmonogram zgodny z uzgodnioną pojemnością. Pobieranie przyrostowe, `ETag` i `If-Modified-Since` ograniczają transfer tam, gdzie źródło je wspiera. User-Agent zawiera nazwę robota i kontakt, o ile źródło nie wymaga innego uzgodnionego identyfikatora. Proxy może służyć do kontrolowanego wyjścia sieciowego lub przełączenia awaryjnego między adresami uzgodnionymi z partnerem. Wspólny limit obejmuje wszystkie adresy. [RFC 9309](https://www.rfc-editor.org/rfc/rfc9309.html)
- `429` spowalnia całą integrację do `Retry-After` lub uruchamia wykładniczy backoff od 30 s do 15 min z jitterem. Trzy kolejne odpowiedzi `429` otwierają obwód na minimum 15 min i uruchamiają alarm. `401`, `403`, CAPTCHA lub komunikat o niedozwolonej automatyzacji wstrzymują adapter oraz wymagają wyjaśnienia z operatorem źródła. Stabilny User-Agent i zatwierdzone adresy zapewniają przewidywalny ruch podczas diagnostyki. [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html)
- Adapter ma wersjonowane parsery, testy kontraktowe i oczyszczone próbki HTML. Canary porównuje kompletność ceny, metrażu i ID oraz wolumen z oczekiwaną porą dnia. Ponad 5% błędnych rekordów w oknie z ≥ 20 rekordami lub brak poprawnego wyniku przy oczekiwanym ruchu blokują zapis z podejrzanej wersji. Alert operacyjny zawiera ID źródła, wersję i przyczynę. Pipeline zachowuje ostatni poprawny stan, a poprawkę można zweryfikować na próbkach i wdrożyć per źródło.

### 4.4 Deduplikacja ofert

1. **Normalizacja.** Ujednolicamy lokalizację, znormalizowany metraż, pokoje, piętro, typ rynku i cenę z walutą. W danych źródłowych oznaczamy poziom geolokalizacji (`building`, `street`, `district`, `unknown`). Opcjonalne sygnatury zdjęć i opisu wymagają zgody z §7. Do modelu tekstowego trafia tekst po usunięciu identyfikatorów kontaktowych, podpisów i szablonów agencji. W produkcie pokazujemy przybliżoną lokalizację, jeśli umowa dopuszcza jej wyświetlanie.
2. **Blokowanie kandydatów.** Wyszukujemy w tym samym mieście i typie transakcji metraż w granicach `max(2 m², 5%)` oraz dla precyzyjnych punktów promień do 500 m w `geography`. Osobna ścieżka dopuszcza ten sam budynek lub ulicę bez punktu oraz wyszukiwanie przez podobieństwo co najmniej dwóch niesztampowych zdjęć, gdy lokalizacja jest przybliżona. Dla powtórnego źródła `(source_id, external_id)` odnajduje bieżącą wersję bez wyszukiwania podobieństwa. pgvector służy do rankingu kandydatów tekstowych. W MVP liczymy dokładny dystans w ograniczonej puli. HNSW można dołączyć po pomiarze czasu i recall. [pgvector](https://github.com/pgvector/pgvector)
3. **Cechy i ograniczenia.** Konflikt wiarygodnych identyfikatorów lokalu, pięter lub budynków blokuje automatyczne scalenie. Cena to słaba cecha, ponieważ pośrednicy publikują różne stawki. Cechy startowe to zgodność lokalizacji 30%, metrażu 20%, pokoi i piętra 15%, sygnatur zdjęć 25%, podobieństwa opisu 8% i ceny 2%. W grupie pokoje i piętro każde pole wnosi połowę wagi. pHash startowo używa dystansu Hamminga ≤ 8 dla hasha 64-bitowego. Zdjęcia logo, rzuty powtarzające się w wielu lokalach i zdjęcia pokazowe mają wagę 0. Dopasowanie zdjęć wymaga co najmniej dwóch odrębnych par, jeśli ma być silnym sygnałem. Dla opisu stosujemy podobieństwo cosinusowe po normalizacji. Brak cechy zmniejsza pokrycie. Dla pewnych danych metraż jest zgodny do 0,5 m², a podobieństwo maleje liniowo do zera na granicy blokowania. Dla pokoi i piętra obowiązuje zgodność dokładna. Gdy oba punkty są precyzyjne, zgodność lokalizacji wynosi 1 do 75 m i spada liniowo do zera przy 500 m. Pewny identyfikator tego samego budynku daje zgodność lokalizacji równą 1. Wynik to ważona suma obserwowanych podobieństw podzielona przez sumę dostępnych wag.
4. **Decyzja.** Zgodny, wiarygodny identyfikator konkretnego lokalu z uzgodnionego źródła może rozstrzygnąć scalenie bez scoringu. W pozostałych przypadkach automatyczny merge wymaga wyniku ≥ 0,90, pokrycia ≥ 0,65, przewagi ≥ 0,08 nad drugim dopuszczalnym klastrem i dwóch niezależnych dowodów. Dowody mogą obejmować zgodny budynek, metraż razem z pokojami i piętrem, dwa unikalne zdjęcia albo zestaw rzadkich, ustrukturyzowanych cech lokalu, np. piętro, dokładny metraż, dwustronną ekspozycję i nietypowy taras. Wymagany jest co najmniej jeden dowód odróżniający konkretny lokal, np. identyfikator lokalu, unikalne zdjęcia lub ustrukturyzowane cechy o potwierdzonej rzadkości w budynku. Dowody współdzielące pola liczą się jako jeden. Dla różnych zdjęć i opisów obowiązuje osobna ścieżka strukturalna: ten sam pewny budynek, metraż zgodny do 0,5 m², te same pokoje i piętro oraz co najmniej dwie dodatkowe niezależnie zebrane cechy charakterystyczne, np. nietypowy taras i zgodna ekspozycja. Wzorzec musi wskazywać dokładnie jeden klaster w budynku, a auto-merge tą ścieżką włącza się dopiero po osobnej walidacji precision ≥ 98%. Jeżeli danych jest zbyt mało, sprawę rozstrzyga kontrola ręczna lub nowe dowody. Przypadki z wynikiem `0,75–<0,90` lub niespełnioną regułą pewności dostają osobny klaster i trafiają do kontroli, bez blokowania szybkiego alertu. Dla słabszych dopasowań system tworzy odrębny klaster. Progi, wagi i klasyfikacja dowodów podlegają kalibracji przed uruchomieniem pilota.
5. **Spójność klastra.** Automatyczny merge sprawdza sprzeczności z wiarygodnymi cechami całego klastra, również gdy B pasuje do A i C, lecz A i C mają sprzeczne piętra. Dla MVP Python serializuje decyzję przez transakcyjną blokadę per miasto podczas krótkiego ponownego odczytu kandydatów i zapisu. I/O, pobieranie zdjęć i inferencja przebiegają poza blokadą. Operator może scalić i rozdzielić klastry z audytem cech, wersji algorytmu i autora decyzji. Scalony klaster otrzymuje przekierowanie, a oczekujące dostawy są konsolidowane według wspólnej grupy alertu. Wcześniej wysłane dostawy zostają w historii. Rozdzielenie przelicza kartę i statystyki, bez wysyłki historycznych alertów.

**AC-11.** Ten sam identyfikator obiektu i rewizja przetworzone równolegle pozostawiają najwyżej jeden rekord źródła i jedną wersję ceny. Dwa różne źródła spełniające regułę auto-merge tworzą w teście równoległym jedną kartę i jedną grupę alertu. Dwa lokale w tym samym budynku, o identycznym metrażu, z tym samym zdjęciem promocyjnym i różnymi pewnymi piętrami pozostają osobnymi kartami.

### 4.5 Poziom odniesienia i wykrywanie okazji

**FR-09.** Punktem odniesienia jest odporny na wartości odstające poziom cen ofertowych. Codziennie o 02:00 UTC Python zbiera ceny mieszkań, których aktywność potwierdzono w ciągu poprzednich 30 dni. Każdy lokal wnosi jedną cenę/m² z ostatniej kwalifikowanej obserwacji do daty migawki. Przy kilku aktywnych źródłach w tej obserwacji wybieramy najtańszy kwalifikowany rekord i jego metraż. Zestaw ograniczamy do mieszkań wtórnych z pełną ceną i metrażem, 15–250 m², o zgodnym mianowniku ceny lokalu. Oferty udziałów, licytacji, zamiany, cen orientacyjnych i niejednoznacznych pakietów są wyłączone ze scoringu. Jeżeli cena wymaga obowiązkowych dopłat o potwierdzonej wartości, karta pokazuje kwotę łączną i rozbicie, a scoring jest dostępny tylko przy kwalifikowanej definicji ceny. Przy nieznanej obowiązkowej dopłacie karta pokazuje ostrzeżenie, a scoring pozostaje niedostępny. Klaster oceniany i jego znane aliasy wyklucza się z próby przed liczeniem statystyki.

Kolejność modelu to dzielnica + przedział metrażu + grupa pokoi (`1`, `2`, `3`, `4+`), następnie dzielnica + przedział metrażu. Przedziały metrażu to `[15,30)`, `[30,45)`, `[45,60)`, `[60,80)`, `[80,110)`, `[110,250]`. Bazą jest mediana `price/m²` po odrzuceniu wartości poza `[Q1 − 1,5 × IQR, Q3 + 1,5 × IQR]`. Przy `IQR = 0` ten etap pomijamy. Minimalna próba wynosi 30 po odrzuceniu odstających. Wysoka pewność wymaga ≥ 60 lokali i pierwszego poziomu, średnia ≥ 30 na którymkolwiek z dwóch poziomów. Przy braku próby lub migawce starszej niż 48 h ocena jest `unavailable`. Migawka przechowuje próbę obliczeniową lub odtwarzalne wejścia z wersją, aby wykluczyć oceniany rekord także na granicy minimalnej liczebności.

```text
cena_m2 = cena_ofertowa_PLN / metraz_m2
rabat_pct = 100 × (mediana_m2 − cena_m2) / mediana_m2
okazja = pewność ∈ {średnia, wysoka} i rabat_pct ≥ próg
```

Ocena to rabat procentowy z opisem, np. „17% poniżej mediany cen ofertowych · Wola · 42 porównywalne lokale · średnia pewność”. Ujemny rabat oznacza cenę powyżej mediany. W nocnym przeliczeniu score aktualizuje sortowanie i karty. Alert o nowej ofercie używa aktualnej zatwierdzonej migawki i zapisuje identyfikator scoringu w decyzji. Przed opóźnioną wysyłką proces uwzględnia bieżący score i treść komunikatu zgodną z bieżącą ceną. Użytkownik widzi datę migawki, przedział metrażu i poziom dopasowania.

**AC-12.** Dla mediany 15 000 PLN/m², ceny 637 500 PLN i powierzchni 50 m² rabat wynosi dokładnie 15%. Oferta spełnia próg 15%, o ile próba ma co najmniej 30 pozostałych lokali. Po odjęciu ocenianego klastra i wartości odstających próbka 29 lokali wymusza przejście na szerszy poziom dzielnicowy lub `unavailable`. Cena lokalu wystawionego na trzech portalach liczy się w próbie raz.

### 4.6 Granice usług i wdrożenie

Docker buduje obrazy `go-web`, `go-ingest`, `go-alerts`, `python-worker` i `python-stats` z przypiętymi wersjami. Docker Compose uruchamia lokalnie również PostgreSQL z PostGIS i pgvector oraz Redis. Produkcja używa zarządzanego PostgreSQL z PITR i replikacją oraz Redis z AOF i monitoringiem. Go web, worker i ingest mają odrębne role bazy. Migracje schematu są kompatybilne wstecz podczas rollout, a rozszerzenia i wersje obrazów sprawdza test odtworzenia środowiska. Graceful shutdown zatrzymuje pobieranie nowych zadań i kończy albo zwalnia rozpoczęte dzierżawy. OpenTelemetry wiąże etapy przez `trace_id`.

| Interfejs MVP | Kontrakt |
| --- | --- |
| `GET /offers`, `GET /offers/{id}` | Lista HTML i fragment HTMX oraz karta. Kursor obejmuje klucz sortowania i ID. Scalony ID kieruje do aktualnej karty. |
| `POST /saved-searches`, `PATCH /saved-searches/{id}` | CSRF, autoryzacja właściciela, walidacja geometrii i limitu planu. `422` dla błędnych danych, `409` dla konfliktu wersji lub limitu planu. |
| `POST /channels/telegram/link`, `POST /channels/{id}/test` | Połączenie przez jednorazowy token i potwierdzenie w sesji. Limity prób i idempotencja po stronie integracji. |
| `POST /billing/checkout`, `POST /webhooks/stripe` | Idempotentne tworzenie sesji zakupu i weryfikacja podpisu na surowym body webhooka. |

## 5. Model danych PostgreSQL

Podstawowe identyfikatory to UUID, czasy to `timestamptz` UTC, kwoty to całkowite `bigint` w groszach, a metraż to `numeric(8,2)`. Cena/m² i rabaty obliczane są z typów dziesiętnych. Geometrie mają SRID 4326. Pola `NULL` oznaczają nieznaną wartość. Zmiany rekordów źródłowych i ceny są identyfikowane rewizją, a nie czasem obserwacji.

| Tabela | Klucze i pola | Integralność i indeksy |
| --- | --- | --- |
| `users` | `id`, `email_normalized`, `password_hash`, `verified_at`, `timezone`, `deleted_at` | `UNIQUE(email_normalized)`, osobne tabele sesji i jednorazowych tokenów z hashami i terminem |
| `saved_searches` | `id`, `user_id FK`, `city_id`, `area geometry(MultiPolygon,4326)`, `max_price_grosz`, `max_price_m2_grosz`, `rooms_min`, `rooms_max`, `discount_min_pct`, `status`, `version`, `activated_at` | `CHECK` zakresów, indeks `(city_id,status,max_price_grosz)`, GiST po `area`, relacja `saved_search_districts`, walidacja wzajemnego wykluczenia obszaru i dzielnic w transakcji |
| `sources` | `id`, `slug`, `status`, `policy_version`, `last_healthy_at`, `freshness_seconds` | `UNIQUE(slug)`, migawka uprawnień dla zdarzeń i redakcja po ich cofnięciu |
| `source_observations` | `id`, `source_id FK`, `external_id`, `observation_key`, `source_revision`, `first_seen_at`, `source_published_at`, `content_hash`, `permitted_payload`, `processing_status` | `UNIQUE(source_id,observation_key)`, indeks rodzina źródłowa + rewizja, payload bez surowego HTML |
| `canonical_properties` | `id`, `city_id`, `district_id`, `location geometry(Point,4326)`, `location_precision`, `state`, `best_listing_id FK`, `current_score_id FK`, `alert_group_id`, `first_seen_at`, `merged_into FK` | GiST po `location` oraz indeks wyrażenia GiST na `location::geography` dla promienia, B-tree `(city_id,district_id,state,first_seen_at,id)`, spójność linków do rekordu należącego do klastra wymusza transakcja |
| `raw_listings` | `id`, `source_id FK`, `canonical_id FK`, `external_id`, `public_url`, `price_grosz`, `area_m2`, `rooms`, `floor`, `market_type`, `state`, `latest_revision`, `first_seen_at`, `last_seen_at` | `UNIQUE(source_id,external_id)`, indeks `(canonical_id,state,price_grosz)`, dodatnia cena i metraż dla wartości znanych |
| `listing_features` | `listing_id FK`, `feature_version`, `photo_hashes`, `text_embedding vector(d)`, `structured_features`, `expires_at` | PK `(listing_id,feature_version)`, wymiar `d` ustalony przez wersję modelu i migrację, wektory porównywane w tej samej wersji |
| `price_history` | `listing_id FK`, `source_revision`, `price_grosz`, `changed_at`, `observed_at` | PK `(listing_id,source_revision)`, indeks `(listing_id,observed_at DESC)`, wpis przy znanej pierwszej cenie i rzeczywistej zmianie ceny |
| `property_cycles`, `property_merge_audit` | Cykl, `alert_group_id`, daty, przekierowania i dowody decyzji | Jeden otwarty cykl per aktywny klaster, rejestr merge i split append-only, aliasy rozwijane do bieżącej grupy |
| `benchmark_snapshots`, `property_scores` | Klucz segmentu, data, wejścia, wersja metody, liczebność, `median_m2`, `discount_pct`, `confidence`, `listing_id` ocenionej ceny | Indeks segment + najnowsza data, score wskazuje migawkę, rewizję ceny i wersję algorytmu |
| `notification_channels`, `saved_search_channels` | `id`, `user_id FK`, `type`, zaszyfrowany identyfikator odbiorcy, `verified_at`, `state`, powiązanie z filtrem | Kompozytowe FK z `user_id` blokują podpięcie kanału innego konta, jeden aktywny endpoint na typ na konto w MVP |
| `notification_matches`, `notification_daily_quota` | Decyzja z `user_id`, `alert_group_id`, `event_type`, `matched_at`, `expires_at`, `score_id`, dopasowane wyszukiwania i rezerwacja limitu | `UNIQUE(user_id,alert_group_id,event_type)`, licznik per `(user_id,local_date)` aktualizowany w transakcji z rezerwacją |
| `notifications_log` | `match_id FK`, `channel_id FK`, `status`, `ready_at`, `lease_until`, `lease_token`, `provider_message_id`, `sent_at`, `delivered_at`, `reason_code` | `UNIQUE(match_id,channel_id)`, częściowy indeks `(ready_at,id)` dla dostaw do podjęcia, osobna `notification_attempts` z ID każdej próby |
| `subscriptions`, `billing_events` | `user_id FK`, `provider_customer_id`, `provider_subscription_id`, `state`, `paid_until`, `entitlement_version`, zdarzenia operatora | Unikalny identyfikator subskrypcji i zdarzenia dostawcy, jeden rekord bieżących uprawnień per konto |
| `outbox_events`, `inbox_events`, `alert_fanout_jobs` | Koperta zdarzenia, terminy ponowienia, potwierdzenie i dzierżawa, trwałe kursory partii | Inbox PK `(consumer,event_id)`, outbox PK `event_id`, indeks po terminie przetwarzania, fan-out unikalny per zdarzenie i partycja |

## 6. Wymagania niefunkcjonalne i metryki sukcesu

### 6.1 Opóźnienia, dostępność i pojemność

**SLO publikacja → przyjęcie przez dostawcę.** p95 ≤ 30 s w ruchomym oknie 7 dni, osobno per zakwalifikowane szybkie źródło i kanał Pro. Punkt startowy to najwcześniejsza wiarygodna publikacja w szybkim, monitorowanym źródle dla danej okazji. Koniec to potwierdzenie dostawcy `sent_at`. Próbka obejmuje dostawy, dla których użytkownik miał aktywny plan, pasujący filtr, dostępny limit i brak celowego odroczenia w chwili dopasowania. Nieudana albo niewysłana kwalifikowana dostawa liczy się jako przekroczenie celu. Awarie źródła ujawnia niezależna kontrola kompletności z danymi partnera lub zgodnym testem syntetycznym. SLO zewnętrzny mierzymy dla ≥100 kwalifikowanych dostaw w przekroju źródło–kanał. Przy mniejszej próbie raportujemy liczebność, procent i surowe czasy z oznaczeniem niskiej pewności.

**SLO wykrycie → przyjęcie.** p95 ≤ 10 s dla kwalifikowanych alertów Pro we wszystkich źródłach, od `first_seen_at`. Źródła bez wiarygodnego czasu publikacji mają raport dla tego SLO. Zegary systemowe synchronizuje NTP. Przyszły lub nierozpoznany znacznik źródłowy oznaczamy jako niewiarygodny, bez podstawiania czasu pobrania.

| Etap ścieżki krytycznej | Budżet projektowy |
| --- | --- |
| Publikacja → pierwsza obserwacja | ≤ 20 s dla oznaczenia źródła jako szybkiego, potwierdzone pomiarem |
| Zapis Go, relay, ranking Python, zapis i emisja | ≤ 5 s |
| Dopasowanie, rezerwacja i potwierdzenie dostawcy | ≤ 5 s |

Wynik jest mierzony na całej ścieżce. Budżety etapów wspierają lokalizowanie opóźnień. Polling co 60 s nie daje podstaw do deklarowania p95 ≤ 30 s od publikacji. Nawet przy krótszym interwale trzeba zmierzyć opóźnienie indeksowania źródła i czas pobrania. Alerty celowo odroczone mają własny cel p95 ≤ 30 s od `ready_at` przy gotowej ofercie i dostępnej kwocie wysyłek. Pro nie gwarantuje czasu wyświetlenia powiadomienia na urządzeniu.

| Obszar | Cel i weryfikacja |
| --- | --- |
| Dostępność aplikacji | ≥ 99,9% miesięcznie dla logowania i listy, mierzone syntetycznie co minutę, z uwzględnieniem przerw wdrożeniowych |
| Dostępność pobierania | ≥ 99% poprawnych zaplanowanych cykli per źródło w 7 dni. Dla push ≥ 99% zaliczonych minut kontroli żywotności i poprawnego odbioru webhooka. Osobno kompletność źródła względem próby referencyjnej |
| Profil obciążenia pilota | 1 000 kont, 5 000 aktywnych filtrów, 100 tys. lokali, 10 obserwacji/s w piku przez 10 min i skok 1 000 dostaw po ciszy nocnej. Test mierzy oba SLO, rosnący backlog, zużycie DB i zgodność z uzgodnionymi limitami kanałów |
| Wydajność listy | p95 ≤ 500 ms po stronie aplikacji przy 30 żądaniach/s, 50 wyników na stronę, reprezentatywne filtry i wielokąty |
| Odzyskiwanie | RPO ≤ 5 min i RTO ≤ 60 min dla awarii bazy. Odtworzenie PostgreSQL PITR, odbudowa strumieni z outbox i test alertów oczekujących przed startem oraz co kwartał |
| Bezpieczeństwo i obserwowalność | TLS, CSRF, role o minimalnych uprawnieniach, rotowane sekrety, redakcja logów, domeny wyjściowe na allowliście, Time-to-detect ≤ 5 min dla zatrzymanej kolejki lub przerwy źródła. Panele operacyjne pokazują opóźnienia, wiek kolejki, błędy parsera, `429`, DLQ i `unknown` |

### 6.2 KPI pilotażu

| KPI | Definicja | Hipoteza lub próg |
| --- | --- | --- |
| Aktywacja | Konta, które w 24 h zweryfikowały e-mail oraz aktywowały pierwszy filtr i kanał / nowe konta | ≥ 50% |
| Użycie alertów | Dostarczone lub przyjęte przez dostawcę okazje z co najmniej jednym kliknięciem karty w 24 h / okazje z przynajmniej jednym kanałem w potwierdzonym stanie wysyłki | ≥ 20% w tygodniu, z deduplikacją per decyzja |
| Przejście Free → Pro | Konta Free z pierwszą płatnością w ciągu 30 dni od aktywacji / dojrzała kohorta aktywowanych kont Free | ≥ 5% |
| MRR | Miesięczna wartość aktywnych opłaconych subskrypcji bez VAT, jednorazowych opłat i zwrotów | 30 aktywnych Pro do końca 3. miesiąca, raport w PLN netto |
| Churn kont Pro | Konta płatne z początku miesiąca, które zakończyły okres płatny i do końca miesiąca nie wróciły / konta płatne na początku miesiąca | ≤ 8% miesięcznie, raport z liczebnością kohorty |
| Deduplikacja | Precision i recall automatycznych połączeń na oznaczonej próbce kandydatów między źródłami, plus osobno odsetek kart z błędnym scaleniem | Precision ≥ 98%, recall ≥ 85% w pilocie |
| Jakość scoringu | Odsetek oznaczonych okazji potwierdzonych przez analityka na podstawie ceny, segmentu, lokalizacji i dostępnych informacji o dopłatach | ≥ 80% w ≥ 100 przypadkach, z wynikiem per segment. Mierzymy też odsetek ofert z dostępnym score |
| Kompletność źródła | Potwierdzone aktywne publikacje z próby referencyjnej prawidłowo zaobserwowane / wszystkie publikacje z próby | ≥ 98% per źródło |

Próba deduplikacji powinna obejmować co najmniej 300 niezależnie oznaczonych par, w tym ≥ 100 prawdziwych par i ≥ 100 par z proponowanego auto-merge. Próba obejmuje bliskich sąsiadów, różne zdjęcia i opisy, ponowne publikacje, sprzeczne parametry i dane niepełne. Zbiór oceny trzymamy poza kalibracją. Wyniki raportujemy wraz z liczebnością i przedziałem ufności. Jakość alertów śledzimy też przez odsetek duplikatów, skargi i liczbę alertów dotyczących nieaktualnych ofert.

## 7. Ryzyka i warunki uruchomienia

| Ryzyko | Decyzja i właściciel |
| --- | --- |
| Brak praw do automatycznego pobierania albo ponownego wykorzystania danych | Product i Legal potwierdzają warunki komercyjnego dostępu, zakres linkowania, dozwolone pola i ochronę bazy, w tym skutki systematycznego pobierania. Publiczna widoczność strony sama nie rozstrzyga zakresu uprawnień. Źródło w produkcji wymaga udokumentowanej podstawy i zatwierdzenia integracji. [Ustawa o ochronie baz danych](https://eli.gov.pl/eli/DU/2001/1402/ogl) · [TSUE C-762/19](https://eur-lex.europa.eu/legal-content/EN/TXT/PDF/?uri=CELEX%3A62019CJ0762) |
| Opisy, zdjęcia i ich pochodne | Domyślny zapis to link i dozwolone parametry oferty. Przetwarzanie obrazu, opisów, pHash i embeddingów jest osobno zatwierdzane per źródło. Przy dopuszczeniu pobiera się treść do pamięci dla wyliczenia cech, z ograniczeniem rozmiaru i czasu. Trwały zapis obejmuje wyłącznie uzgodnione cechy. Analiza prawna uwzględnia zastrzeżenia uprawnionych i warunki korzystania także przy rozważaniu wyjątku TDM. [Dyrektywa 2019/790, art. 4](https://eur-lex.europa.eu/legal-content/PL/ALL/?uri=CELEX%3A32019L0790) · [Polskie wdrożenie](https://eli.gov.pl/eli/DU/2024/1254/ogl) |
| RODO i niezamierzone utrwalenie danych sprzedawcy | Adapter stosuje allowlistę pól, usuwa telefony, e-maile, nazwiska, EXIF i parametry URL umożliwiające śledzenie. Adres lub dana pochodna potencjalnie identyfikująca osobę przechodzi odrębną ocenę celu, podstawy i retencji. Przy danych konta właściciel prywatności dokumentuje podstawy, obowiązki informacyjne, obsługę praw i umowy lub role dostawców, w tym transfery. [RODO, art. 5, 6, 13–14, 25, 28, 32 i rozdz. V](https://eur-lex.europa.eu/legal-content/PL/TXT/?uri=CELEX%3A32016R0679) |
| Spory o subskrypcję | Product i Legal zatwierdzają ujawnienie ceny i odnowienia, komunikat o obowiązku zapłaty, ścieżkę anulowania, reklamacji i odstąpienia odpowiednią dla usługi cyfrowej. Log zakupu przechowuje wersję warunków i potwierdzenia. [Ustawa o prawach konsumenta](https://isap.sejm.gov.pl/isap.Nsf/download.xsp/WDU20240001796/T/D20241796L.pdf) |
| Utrata aktywności źródła albo zmian w danych | Engineering monitoruje liczbę i świeżość rekordów, pokazuje stan w aplikacji i uruchamia playbook adaptera. Product wstrzymuje oznaczenie źródła jako szybkiego po trwałym niespełnieniu SLO. |
| Fałszywe scalenie i zawyżony rabat | Data/QA prowadzą ręczną kontrolę próby i walidują zmiany modelu przed publikacją. Przełączniki per wersja pozwalają wyłączyć automatyczny merge lub scoring. Użytkownik może zgłosić błędne połączenie lub cenę z karty. |
| Wyciek przez integracje i dane wejściowe | Engineering blokuje pobrania URL spoza uzgodnionych domen, ogranicza przekierowania, separuje poświadczenia usług, weryfikuje podpisy webhooków, renderuje dane jako tekst i testuje izolację kont. |

**Retencja startowa.** Obserwacje do 30 dni, cechy i historia cen do 180 dni od dezaktywacji źródłowej publikacji, dane operacyjne alertów do 90 dni, kopie do 30 dni. Krótszy limit umowny lub wynikający z oceny prywatności ma pierwszeństwo. Zmiana uprawnień źródła zatrzymuje ingest i wysyłki zależne od tego źródła. Zadanie czyszczenia obejmuje dane źródłowe, cechy, linki, migawki wymagające przeliczenia i nieprzetworzone rekordy. Po odtworzeniu kopii system przed wznowieniem odtwarza rejestr usunięć i blokad. Dane rozliczeniowe mają odrębny harmonogram, ustalony przed uruchomieniem Pro.

### Kolejność wdrożenia i kryteria gotowości

| Etap | Odpowiedzialność | Warunek zakończenia |
| --- | --- | --- |
| 1. Źródła i kontrakty | Product, Legal, Go | Uzgodnione zasady dla dwóch źródeł, sprawdzony mechanizm czasów publikacji, test adapterów na danych syntetycznych lub uprawnionej próbce |
| 2. Pipeline i dane | Go, Python, Data | Katalog i historia działają w środowisku testowym, ponowienia nie dublują zapisów, awaria Redis jest odtwarzalna i brakujące źródło daje poprawny stan |
| 3. Produkt i rozliczenia | Go, QA | Przechodzą AC-01–AC-12, test izolacji kont, przejścia DST, utrata odpowiedzi dostawcy, negatywne przypadki deduplikacji i testy Stripe w sandboxie |
| 4. Beta i start Pro | Product, SRE, QA | Minimum jedno źródło kwalifikuje się do oznaczenia szybkiego, dwa źródła zasilają katalog, 7 dni pomiaru SLO z dostateczną próbką dla deklarowanych szybkich kanałów, osiągnięte progi jakości, sprawdzone przywrócenie bazy, obsadzony dyżur i działająca ścieżka anulowania |

| Scenariusz odbioru operacyjnego | Oczekiwany wynik |
| --- | --- |
| Utrata Redis po `XADD` i przed zapisem konsumenta | Rekonsyliacja odtwarza zdarzenie z outbox. Cena i decyzja mają pojedynczy zapis biznesowy. |
| Restart po commit konsumenta i przed `XACK` | Następny konsument odczytuje inbox i kończy ACK. W systemie pozostaje jeden wynik i jedno zdarzenie downstream. |
| Awaria adaptera podczas niepełnego przebiegu | Żadna oferta nie zostaje potwierdzona jako usunięta. Karta pokazuje świeżość zgodnie z oknem źródła, a alarm operacyjny powstaje w 5 min według odpowiedniej kontroli. |
| Dostawca mógł przyjąć wiadomość, ale odpowiedź zaginęła | Dostawa przechodzi w `unknown`, jeśli dostawca nie daje idempotencji ani uzgodnienia statusu. Można ją odnaleźć po ID próby i metrykach kanału. |
| Cofnięcie uprawnień do źródła z oczekującą wysyłką | Integracja zatrzymuje pobieranie, dostępne źródła niezależne zasilają kartę, a dostawa zależna od cofniętych danych odpada przy ponownej walidacji. |

Decyzje wymagane przed betą to wybór źródeł i metody dostępu, potwierdzenie zgód na przetwarzanie cech, wybór dostawcy e-mail, warunki pilotażowej ceny Pro oraz zatwierdzenie mapy dzielnic i licencji geokodera. Publiczny opis szybkości obowiązuje w granicach zmierzonego pokrycia źródeł i kanałów.
