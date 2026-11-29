# Plan wdrożenia agregatora nieruchomości do portfolio

**29 listopada 2026 · projekt jednoosobowy · wydanie docelowe `v0.1.0`**

Zakres produktu określa [PRD agregatora](PRD-AgregatorNieruchomosci.md). Pierwsze wydanie pokazuje pełny przepływ od dwóch formatów wejściowych do jednej karty mieszkania i alertu. Portfolio ma odpowiedzieć na dwa pytania rekrutera: „Czy potrafię sam uruchomić projekt?” i „Czy autor rozumie, co stanie się z danymi, gdy coś pójdzie źle?”.

Budujemy w układzie z PRD: Go obsługuje adaptery, HTTP i widoki HTML z HTMX i Tailwind, Python odpowiada za przetwarzanie paczek, a PostgreSQL przechowuje dane i zadania. Całość działa przez Docker Compose. Dane są syntetyczne. Zgody na rzeczywiste feedy, RCN, ocena okazji, płatności i publiczny hosting mogą mieć osobne etapy po wydaniu portfolio.

## 1. Plan wydań i pull requestów

| Etap | Zakres PR i wymagania PRD | Co można sprawdzić po scaleniu | Szacunek |
| --- | --- | --- | --- |
| 0. Ustalenie kontraktu | Issue o zakresie v1, macierz przypadków, minimalny szkic katalogu i karty, decyzja o granicy Go–Python. | Da się prześledzić jednostki ceny i metrażu, przejścia stanów paczki oraz regułę kwalifikacji alertu. Scenariusz demonstracyjny ma oczekiwany wynik po każdej paczce. | 1 sesja |
| 1. Uruchamialny katalog | Pierwszy pionowy przekrój. Go, Postgres, migracja, Compose, HTML z paczką bazową A-101, startowe CI. FR-05 i NFR-06 w podstawowym zakresie. | Po zimnym starcie katalog pokazuje A-101 za 690 000 zł. Sprawdzenie zdrowia usług weryfikuje gotowość bazy i migracji. | 2 sesje |
| 2. Dwa adaptery i trwały import | JSON A i CSV B, walidacja i normalizacja w Go. Worker Python, transakcja importu, rewizje i ponowienie. FR-01–03, część FR-10 i NFR-05. | Dwie paczki są odczytywane z repo. Zła druga linia nie zapisuje poprawnej pierwszej. Restart workera i ponowienie paczki dają jeden wynik biznesowy. Na tym etapie katalog może jeszcze pokazywać osobne publikacje dla dwóch źródeł. | 2–3 sesje |
| 3. Jedna karta i cykl życia publikacji | Reguła grupowania, wybór publikacji reprezentatywnej, zmiana ceny i wycofanie. FR-04–05. | A-101 i B-501 tworzą jedną kartę z różnicą 15 000 zł. B-502 zostaje osobno. Po wycofaniu tańszego źródła karta pokazuje 690 000 zł. Po wycofaniu obu przechodzi w archiwum pod dotychczasowym URL. | 2–3 sesje |
| 4. Zapisane wyszukiwania | Filtry katalogu, paginacja i zapisy per sesja. Izolacja zaczyna obowiązywać w pierwszym publicznym punkcie mutacji, a tutaj obejmuje również filtry. FR-06–07, NFR-04. | Granica budżetu działa co do złotówki. Dwie sesje nie widzą wzajemnych danych. Refresh i restart zachowują zapis. Czwarty filtr daje czytelny komunikat. | 2–3 sesje |
| 5. Alert i odtwarzanie demo | Transakcyjny zapis alertu, skrzynka, licznik, kontrolka importu i widoczne stany. FR-08–10. | Dwa pasujące filtry dają jeden alert dla A-201. Brak alertu dla A-202, aktualizacji ceny i kolejnej publikacji tego samego lokalu. Ponowienie kliknięcia w import nie zużywa następnego kroku. | 2–3 sesje |
| 6. Odbiór i wydanie | E2E, QA w przeglądarce, pomiary, README, nagranie i wydanie. FR-11, NFR-01–06. | Osoba spoza projektu uruchamia repo i odtwarza demo. README podaje rzeczywisty status testów i pomiarów, a GitHub Release wskazuje powtarzalny scenariusz. | 3–5 sesji |

**Szacunek planistyczny** to 14–20 sesji skupionej pracy, do przeliczenia po pierwszym pionowym przekroju. Wiersz może mieć kilka PR-ów. Jeżeli zmiana obejmuje niezależne zachowania lub jej przegląd wymaga skakania między wieloma obszarami, dzielimy ją przy najbliższym działającym przekroju. Każdy scalony etap da się uruchomić i wyjaśnić na aktualnych danych demo.

## 2. Przegląd planu przed kodowaniem

Z [GStack](https://github.com/garrytan/gstack#the-sprint) bierzemy kolejność pracy **Think → Plan → Build → Review → Test → Ship → Reflect**. Nazwy poniżej identyfikują praktyki z GStack. Można wykonać je jako zwykłe przeglądy na podstawie aktualnego PRD i diffu.

| Praktyka | Zastosowanie w tym repo |
| --- | --- |
| `/office-hours`, `/plan-ceo-review` | Jednorazowo przed kodem. Zamknąć zakres v1 wokół katalogu, karty i alertu. Sprawdzić, czy każda funkcja daje coś istotnego do scenariusza portfolio. |
| `/plan-design-review`, `/plan-devex-review` | Sprawdzić cztery pierwsze stany: katalog, karta z dwiema cenami, oczekujący import i alert. Potem przejść od sklonowania repo do pierwszej karty według szkicu README. |
| `/plan-eng-review` | Przed zmianą kontraktu, migracją i logiką współbieżną narysować granicę transakcji, zapisać niezmienniki i przypisać im przypadki testowe. |
| `/review` i `/qa-only` | W przeglądzie kodu sprawdzić błędy semantyczne, wyścigi i osłabione asercje. Osobno przejść aktualne demo i zapisać obserwacje oraz kroki odtworzenia. Potwierdzony błąd poprawić z testem regresji. |
| `/gstack-ship` i `/retro` | Sprawdzić zmiany, CI i opis uruchomienia przed wydaniem. Po działającym wydaniu zapisać jedną decyzję, która się sprawdziła, i jedną zmianę procesu na kolejną iterację. |

Praktyka `/gstack-ship` obejmuje w swoim narzędziu zdalne operacje Git. W tym planie autor inicjuje publikację i sam sprawdza diff przed push, scaleniem lub wydaniem. GStack jest odniesieniem do procesu. Instalacja i uruchomienie jego komend są osobnymi czynnościami. [GStack, przegląd inżynierski](https://github.com/garrytan/gstack/tree/main/plan-eng-review) · [GStack, przegląd kodu](https://github.com/garrytan/gstack/tree/main/review)

## 3. Decyzje inżynierskie i przypadki do odbioru

Na początku zapisz jeden krótki ADR o paczkach i transakcji. Pokaż rozważone rozwiązania, powód wyboru PostgreSQL jako kolejki i warunek, który uzasadniłby osobny broker. W tym samym dokumencie utrwal wersję kontraktu Go–Python i ustalenia potrzebne przed etapami 2–5:

- **Cena i metraż.** Go przelicza jednostki raz na wejściu. Grosze i cm² są liczbami całkowitymi. Cena 690 000 PLN to 69 000 000 gr. Metraż 50,40 m² to 504 000 cm². Cena i parametry wyświetlane na karcie pochodzą z tego samego rekordu.
- **Idempotencja i korekty.** Rewizja porządkuje publikację, a `batch_id` identyfikuje niezmienną paczkę w sesji i źródle. Błąd przejściowy pozwala powtórzyć tę samą paczkę. Poprawiona treść wymaga nowego ID paczki. Demo może pokazać oba przypadki jako osobne akcje.
- **Most Go–Python.** Adaptery zapisują ujednoliconą paczkę i zadanie. Worker obejmuje jedną transakcją wynik domenowy, alerty i zatwierdzenie zadania. Krótko blokuje logiczną sesję podczas zmian. Token dzierżawy uniemożliwia zapis przez spóźnioną próbę. Test używa rzeczywistej bazy i kontrolowanej synchronizacji, ponieważ mock nie sprawdzi blokad ani ograniczeń SQL.
- **Granica filtra.** Zapis wyszukiwania i zapis wyników importu używają tej samej kolejności blokowania sesji. Stan filtrów przed zapisem nowej karty decyduje o alercie. Wartość karty pochodzi z końcowego stanu całej paczki. Przycisk importu żąda konkretnego kroku. Retry poprzedniej akcji nie uruchamia następnego.
- **Jedna definicja dopasowania.** Dla wspólnych kryteriów lista i worker korzystają ze wspólnego zapytania, jeśli da się je wpiąć bez utrudniania odczytu kodu. Gdy ścieżki wymagają dwóch implementacji, obie uruchamiają ten sam zestaw tabelarycznych przypadków granicznych w CI. Różna interpretacja limitu ceny stanowi błąd odbioru.

| Niezmiennik | Dowód wymagany przy odbiorze |
| --- | --- |
| Paczka ma jeden skutek biznesowy | Dwie próby przetwarzania w osobnych połączeniach, przerwanie po rezerwacji, wznowienie po wygaśnięciu dzierżawy i próba zapisu starym tokenem. Test sprawdza stany tabel, cenę, historię i liczbę alertów. |
| Niższa rewizja nie wskrzesza publikacji | Wycofanie rev 3 przed upsertem rev 2, także dla nieznanego ID. Kolejna poprawna rewizja jest obsługiwana zgodnie z PRD. |
| Tożsamość lokalu wymaga pewnych danych | Ten sam budynek i metraż przy różnych ID lokalu dają dwie karty. Brak klucza, wielu kandydatów i sprzeczność z istniejącą grupą mają dedykowane przypadki. |
| Alert powstaje raz i we właściwej sesji | Dwa filtry, ponowienie kroku, dwie sesje i osobne testy zapisu filtra przed oraz po imporcie. Alert do archiwalnej karty zachowuje cenę z chwili dopasowania. |
| Błąd jest zrozumiały | Zła paczka ma numer wiersza i pole w komunikacie. Poprzedni katalog pozostaje dostępny. Test E2E sprawdza ekran i trwały stan, którego oczekuje użytkownik. |

## 4. Zasady pracy z kodem i AI

Zasady inspirowane uwagami Karpathy’ego zamieniamy na cztery działania. Źródłem ich zapisu jest repozytorium społecznościowe. [Karpathy-inspired coding guidelines](https://github.com/multica-ai/andrej-karpathy-skills/blob/main/CLAUDE.md)

1. **Przed edycją zapisz decyzję i warunek powodzenia.** Issue wskazuje jedno zachowanie, pasujący FR i dowód. Przykład: „Przy wycofaniu najtańszej publikacji karta zachowuje ID i wraca do ceny 690 000 zł, co sprawdzi test na dwóch paczkach”.
2. **Wybierz najmniejszą implementację, która przechodzi ten przypadek.** Dwa jawne adaptery wystarczą. Interfejs pluginów lub framework do zdarzeń ma sens po pojawieniu się konkretnego przypadku, który go wymaga. Powód każdej nowej zależności zapisujemy w PR.
3. **Ogranicz diff do celu.** Review sprawdza, czy każda zmiana służy zachowaniu z issue albo jego weryfikacji. Formatter, zmiana struktury katalogów i ogólny refactor trafiają do oddzielnego PR, gdy jest dla nich powód. Nazwy mają wynikać z domeny, np. `ListingRevision`, `ImportBatch` i `SavedSearch`.
4. **Sprawdź efekt samodzielnie.** Przy poprawce zacznij od odtworzenia błędu. Przy nowej regule pokaż test, który rozróżnia poprawne i błędne zachowanie. Autor przegląda cały diff, uruchamia odpowiedni scenariusz i umie wyjaśnić własnymi słowami granicę transakcji, indeks lub zależność dodaną do projektu.

**Szablon małego PR** ma cztery części: zmiana i jej powód, powiązany FR lub issue, polecenie i faktyczny wynik weryfikacji oraz kompromis istotny dla przeglądu. Do zmiany w interfejsie dodaj dwa obrazy wyłącznie tam, gdzie pokazują istotną różnicę, np. stan dwóch źródeł przed i po wycofaniu. Gdy test nie przechodzi, opisz przyczynę i zachowaj wymaganie testu. Zmiana progu, wyłączenie asercji lub wydłużenie timeoutu wymaga udokumentowanego uzasadnienia.

## 5. GitHub i weryfikacja

- **Repo i zakres**. Zaplanować anglojęzyczne README dla odbiorcy technicznego i polski scenariusz demo dla agencji. Przed założeniem zdalnego repo ustalić nazwę, właściciela i licencję. W bieżącym workspace istnieje lokalny Git bez commitów i zdalnego repo. Do folderu publicznego mają trafić wybrane dokumenty, kod i dane syntetyczne. Stare PRD i zewnętrzny raport mogą służyć jako materiały robocze.
- **Przepływ pracy**. Użyć `main`, krótkich gałęzi `codex/<zakres>` i małych PR powiązanych z issues. Prowadzić jeden otwarty PR wdrożeniowy naraz. W repo solo podstawą scalenia są testy i ręczny przegląd autora. Zabezpieczenie `main` ma wymagać działających status checks, gdy pozwala na to plan GitHuba. [GitHub, ochrona gałęzi](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)
- **CI od pierwszego działającego PR**. Formatowanie Go, `go vet`, testy Go i Python. Potem dodać integrację z PostgreSQL i krótki E2E na danych z README. Zależności oraz narzędzia mają zapisane wersje, a workflow pull requesta używa minimalnych uprawnień i syntetycznych danych. Błąd CI pozostawia log i komendę do lokalnego odtworzenia. [GitHub, bezpieczeństwo Actions](https://docs.github.com/en/actions/reference/security/secure-use)
- **QoS i QA wydania**. Przed tagiem sprawdzić zimny start z pustej bazy, restart, izolację dwóch sesji, widok na telefonie i klawiaturę. Ręcznie przejść kartę oraz alert w Chrome i Firefox. Dla pomiarów zapisać profil sprzętu, liczebność próby i p95 według PRD. Twarde asercje funkcjonalne blokują CI, a pomiary opóźnienia wykonuje się na opisanym środowisku kontrolnym. Wydanie podaje nieosiągnięte lub niezweryfikowane cele.

## 6. Materiał do rozmowy rekrutacyjnej

Narrację budujemy wokół jednej sytuacji. Kupujący widzi dwie ceny tego samego mieszkania. Może sprawdzić pochodzenie obu publikacji i zobaczyć, co system zrobi, gdy tańsze źródło zniknie. W interfejsie najważniejsze są cena, status i źródło, ułożone zgodnie z decyzją, którą użytkownik podejmuje w danym momencie. Każdy ekran pokazuje też odpowiedni stan pusty lub błąd zamiast obietnic o skali produktu.

Na stronie repo umieść **zrzut rzeczywistej karty, polecenie startu, 90-sekundowe nagranie i diagram danych**. W nagraniu pokaż przejście 690 000 → 675 000 zł, zapis filtra, jeden alert i powrót do 690 000 zł po wycofaniu. Dołącz link do jednego PR z testem regresji i jednego ADR. Najbardziej osobisty fragment README to krótki opis prawdziwej decyzji autora, np. jakie informacje wystarczają, by uznać dwa ogłoszenia za ten sam lokal, i co aplikacja robi, gdy ich brakuje.

Przygotuj się do samodzielnej demonstracji trzech rzeczy: jak przechodzi paczka Go–Python–PostgreSQL, jak sprawdziłeś odzyskanie po przerwaniu workera oraz jak wyjaśniasz różnicę między osobną publikacją i osobnym mieszkaniem. W CV opisz funkcje i zweryfikowane wyniki. Dane demo i pomiary lokalne oznacz wprost.

## Pierwsze zadanie

**Issue 01 — katalog z jednym mieszkaniem po pierwszym uruchomieniu.** Ustal kontrakt rekordu A-101 i wstępny scenariusz odbioru. Dodaj najkrótszą ścieżkę Go → PostgreSQL → HTML, migrację i uruchomienie przez Compose. Warunek odbioru: pusty wolumen startuje bez ręcznych kroków, a lista pokazuje dokładnie jedną bazową kartę A-101 za 690 000 zł. Test smoke wykonuje tę samą ścieżkę co osoba czytająca README. Potem drugi PR wprowadza granicę Go–Python oraz import faktycznego pliku.
