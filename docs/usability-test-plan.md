# Test użyteczności demo

## Cel i granice

Sprawdzić, czy osoba spoza projektu potrafi samodzielnie odnaleźć lokal z zapisanym filtrem, rozpoznać dwie publikacje tego samego mieszkania i znaleźć alert o nowym lokalu. Test dotyczy zrozumiałości gotowego demo, nie jakości wyceny ani skuteczności na prawdziwych portalach.

Wynik docelowy z planu portfolio: **co najmniej 2 z 3 uczestników kończy scenariusz w 3 minuty, bez podpowiedzi**. Wyniku nie wolno deklarować, dopóki trzy sesje nie zostaną faktycznie przeprowadzone i zapisane.

## Uczestnicy i przygotowanie

- Zrekrutuj 3 osoby, które nie pracowały przy projekcie. Jeśli to możliwe, wybierz osoby, które niedawno szukały mieszkania lub śledzą rynek nieruchomości.
- Przed sesją uruchom demo i sprawdź je od nowa w osobnym profilu przeglądarki. Zresetuj scenariusz do kroku 0.
- Przygotuj stoper i formularz z sekcji „Notatki”. Nie podpowiadaj nazw przycisków ani kolejności działań.
- Nie nagrywaj obrazu ani głosu domyślnie. Nie zbieraj nazwisk, adresów e-mail ani danych o transakcjach uczestnika. Oznacz notatki P1, P2 i P3.
- Start czasu: pierwsza chwila, gdy uczestnik widzi działający katalog. Konfiguracja Dockera i pobieranie obrazów nie wchodzą do trzyminutowego pomiaru; onboarding uruchomieniowy oceniaj osobno.

## Instrukcja dla prowadzącego

Przeczytaj bez parafrazy:

> Wyobraź sobie, że szukasz dwupokojowego mieszkania na Woli za nie więcej niż 700 tysięcy złotych. Sprawdź, co pojawi się w tym katalogu, kiedy system pobierze kolejne ogłoszenia. Powiedz na głos, co rozumiesz i co próbujesz zrobić. Nie będę podpowiadać, ale możesz zakończyć w dowolnej chwili.

Uruchom stoper po przeczytaniu instrukcji. Nie tłumacz, czym jest karta, publikacja, zapisany filtr ani alert. Jeśli uczestnik utknie, odczekaj 10 sekund, zapisz problem i pozwól mu kontynuować. Każdą podpowiedź oznacz jako pomoc; sesja z pomocą nie spełnia kryterium „bez podpowiedzi”.

## Oczekiwane zadania

Uczestnik powinien samodzielnie:

1. Odfiltrować katalog do Woli, dwóch pokoi i budżetu 700 000 zł oraz zapisać wyszukiwanie.
2. Zaimportować następną paczkę i stwierdzić, że B-501 oraz A-101 są pokazane jako publikacje jednego mieszkania, a B-502 pozostaje osobną ofertą.
3. Zaimportować kolejną paczkę, znaleźć nowy alert i ustalić, które mieszkanie dopasowało się do zapisanego filtra.
4. Otworzyć alert lub kartę i wskazać, gdzie sprawdzić źródła oraz zmianę ceny.

Za pełne ukończenie uznaj tylko poprawne wykonanie wszystkich czterech zadań. Zapisz osobno, czy uczestnik rozumiał różnicę między mieszkaniem a publikacją oraz czy potrafił wskazać źródła danych.

## Decyzje po sesjach

- **Sukces:** co najmniej 2/3 pełnych ukończeń bez podpowiedzi w czasie ≤180 s.
- **Częściowy sukces:** zadania 1–3 zakończone, ale uczestnik nie potrafił wyjaśnić zgrupowania lub odnaleźć historii/źródeł. Popraw etykiety i kolejność informacji przed dodatkowymi funkcjami.
- **Niepowodzenie:** mniej niż 2 osoby kończą albo potrzebują podpowiedzi. Nie dodawaj nowych funkcji; wybierz najczęściej blokujący krok, zmień interfejs lub instrukcję i powtórz test na nowych osobach.
- Nie uogólniaj preferencji rynkowych ani gotowości do płacenia z trzech testów. To mała próba użyteczności, nie walidacja popytu.

## Formularz obserwacji

| Pole | P1 | P2 | P3 |
| --- | --- | --- | --- |
| Czas całkowity (sekundy) |  |  |  |
| Zadanie 1: filtr i zapis |  |  |  |
| Zadanie 2: grupowanie publikacji |  |  |  |
| Zadanie 3: nowy alert |  |  |  |
| Zadanie 4: źródła/historia ceny |  |  |  |
| Podpowiedzi potrzebne (krok) |  |  |  |
| Pomyłki lub moment zawahania |  |  |  |
| Uczestnik wyjaśnił „mieszkanie vs publikacja”? |  |  |  |
| Dosłowna krótka obserwacja (bez danych osobowych) |  |  |  |

Po sesjach podsumuj liczbę ukończeń, medianę czasu, kroki wymagające pomocy i jedną zmianę interfejsu do sprawdzenia. Zachowaj wyłącznie anonimowe obserwacje.
