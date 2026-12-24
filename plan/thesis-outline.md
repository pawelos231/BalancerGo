# Roboczy spis treści pracy inżynierskiej

Stan: 2026-12-13. Uzgodniono kolejność głównych części pracy. Rozdział
Architecture ma poniżej osobny plan opracowania i kontroli jakości;
szczegółowe podrozdziały i ich objętość pozostają propozycją do dopracowania.
Zasady redakcji: [styl pracy](thesis-style.md).
Język pracy i spisu treści: **angielski**. Notatki planistyczne mogą pozostać
po polsku. Angielski szkielet 12 rozdziałów znajduje się w
[thesis.tex](../papers/enginering-thesis/output/thesis.tex), a skompilowany
[PDF](../papers/enginering-thesis/output/thesis.pdf) zachowuje szablon uczelni.

Postęp tekstu — 2026-12-12: zgodnie z decyzją autora skrócono Introduction
do około 470 słów łącznie z nagłówkami i przypisem (cel: 400–500 słów).
Wstęp obejmuje cztery podsekcje: 1.1 „Context and Problem”, 1.2 „Motivation”,
1.3 „Objectives and Scope” oraz 1.4 „Outcome and Thesis Organization”.
W aktualnym PDF zajmuje strony 5–6. Sekcja 1.3 określa zakres i granice modelu;
sekcja 1.4 przedstawia wstępny wynik wykonania i mapę dalszych rozdziałów.
Twierdzenia odwołują się do dokumentacji IPVS, RFC TCP i ns-3.
Motywacja dotyczy wyspecjalizowanego przepływu eksperymentów L4. Nie opierać
jej na „przestarzałym UI” ns-3: dokumentacja rozwojowa opisuje przeglądarkowy
PyViz. Poszerzona weryfikacja potwierdziła gotowe częściowe alternatywy:
rozszerzenie OFSwitch13 ma przykład wyboru backendów TCP, a publiczny
symulator CHEETAH porównuje przydziały połączeń L4 bez szczegółów pakietów.
Nie uzasadniać własnego narzędzia twierdzeniem o braku takich rozwiązań ani
konieczności napisania LB od zera w ns-3. Sprawdzona wersja OFSwitch13
deklaruje zgodność z ns-3.38–3.40; nie sprawdzono jej działania z naszą
referencją ns-3-dev. Sekcja 1.4 i jej przypis wymieniają trzy konfiguracje
wstępnego benchmarku: 46 720 B przy 10 Mbit/s, 1 MiB i 256 MiB przy 100 Mbit/s.
Wynik 7,86× dotyczy największego przypadku i historycznych wersji z pomiaru
2026-12-06. Dodano odsyłacz do rozdziałów 10–11; rozszerzenie weryfikacji
wydajności na więcej workloadów pozostaje zaplanowane, a nie wykonane.
Postęp Architecture — 2026-12-13: dodano podsekcję 2.1 „System Overview
and Communication” oraz własną ilustrację frontend–Go–PostgreSQL.
Podsekcja zajmuje strony 7–8 PDF. Trwa autorskie review ilustracji:
rozdzielono ścieżki HTTP scenariuszy i wyników, wyśrodkowano rysunek względem
kartki, wyniesiono nagłówki nad granice aplikacji i uproszczono etykiety.
Wcześniejsze raporty pozostają w `.repo-backups/thesis-reviews/2026-12-13-system-overview/`
i `.repo-backups/thesis-detectors/architecture-overview-2026-12-13/`;
nie opisują kontroli najnowszej redakcji. Zgodnie z aktualizacją autora pięć
review i detektory wracają dopiero po ukończeniu sekcji Architecture.
Reszta Architecture, pozostałe
rozdziały i streszczenie pozostają do opracowania.

Kolejny etap — 2026-12-13: podsekcja 2.2 „Experiment Model and Forwarding
Modes” dodaje topologię N klientów / jeden LB / M backendów, rozwinięcie
zasobów ingress/egress, jawnie opcjonalne CPU i porównanie NAT/DSR/tunnel.
Tekst i dwie grafiki zajmują strony 9–12 PDF. Autor zlecił dla tego etapu
pięć niezależnych review bez detektorów; jest to wyjątek od wcześniejszego
odroczenia review całego Architecture. Artefakty:
`.repo-backups/thesis-reviews/2026-12-13-experiment-model/`.
Końcowa wersja V4 przeszła wszystkie pięć ocen bez wymaganych poprawek.
CPU* i wspólna notka oznaczają opcjonalność kosztów hosta; zachowano też
przerywany blok i obejście CPU. Różnicę względem ns-3 ograniczono do
naszego natywnego wariantu referencyjnego, bez ogólnego twierdzenia o braku
możliwości modelowania CPU w ns-3. Sprawdzono istniejące testy ścieżek,
współdzielonych zasobów i CPU; kod modelu pozostał bez zmian.

Podsekcja 2.3 „Responsibilities and State Ownership” jest napisana:
300 słów tekstu głównego na stronie 13 PDF. Zawiera krótką mapę ról
i własności stanu, z odwołaniem do figury 1 zamiast nowej grafiki o tej
samej komunikacji. Geneza wykonania została sprawdzona w kodzie prototypu
`57d8135` sprzed migracji `d4120ab`; szczegóły pozostają do rozdziału DES.
Detektory i pełny cykl review dla 2.3 pozostają odłożone do ukończenia
Architecture. Materiały: `.repo-backups/thesis-reviews/2026-12-13-state-ownership/`.
Aktualizacja autora: opis control plane rozróżnia zachowanie wag bazowych
przez `static` i proponowanie zmienionych wag przez polityki adaptacyjne.
`static` nie wymusza równych wag; przy domyślnej inicjalizacji każda wynosi 1.

Podsekcja 2.4 „Backend Readiness and Availability” jest napisana:
213 słów tekstu głównego oraz ilustracyjna oś czasu na stronie 14 PDF.
Rozdziela dostępność fizyczną, active/drain i zdrowie obserwowane przez LB;
krótko wyjaśnia nowe przydziały, istniejące mapowania oraz skutki awarii
i usunięcia. Szczegóły transportu sond pozostają do rozdziału o sieci.
Aktualizacja autora z 2026-12-14: zachowanie mapowań po awarii opisano jako
celową decyzję architektoniczną. Klienci reagują na brak odpowiedzi przez
mechanizmy TCP, a LB poznaje awarię przez sondy z opóźnieniem pokazanym
na figurze 4; nie następuje natychmiastowe globalne usunięcie powiązań.
Opis i grafikę sprawdzono względem kodu; pełny cykl review oraz detektory
pozostają odłożone. Materiały:
`.repo-backups/thesis-reviews/2026-12-13-backend-readiness/`.
Podsekcja 2.5 „Controlled Randomness and Reproducibility” jest napisana:
281 słów tekstu głównego na stronie 15 i figura 5 na stronie 16. Panel (a)
pokazuje profil → przygotowany sampler → czas obsługi CPU, z osobnym
strumieniem zasobu. Panel (b) przedstawia ograniczony rozkład t-Studenta
i pierwsze 64 losowania z backendowej implementacji dla ustalonego seeda.
To ilustracja modelu, nie empirycznie dopasowany koszt rzeczywistego CPU.
Wzory i algorytmy samplerów pozostają do późniejszych części pracy.
Późniejsza korekta autora z 2026-12-14 przedstawia opcjonalność profili
na przykładzie opóźnienia zamiast strat: `travel 5ms` jest stałą wartością,
a profil pozwala losować czas podróży przy kolejnych transmisjach.
Opis seeda uproszczono do odtwarzania generatorów i sekwencji liczb;
te same profile i wywołania samplerów odtwarzają próbkowane wartości.
Zastrzeżenia o zegarze `real` pozostają do rozdziału o control plane.
Dla tej korekty autor wyłączył review i kontrole AI. Poniższe raporty
całościowe pozostają historyczną kontrolą wersji V2 sprzed korekty.

Cały szkic Architecture zajmuje strony 7–16. W dniu 2026-12-14 przeszedł
pięć niezależnych całościowych review i końcową kontrolę poprawek.
Wersja V2 doprecyzowuje powtarzalność przy wirtualnym zegarze decyzji,
niedeterministyczny wpływ opcjonalnego zegara rzeczywistego i możliwe
pominięcia historii pod presją zapisu. Usunięto sugestię, że limit mapowań
jest właściwością udostępnioną w kontrakcie scenariusza.
Pięć końcowych ocen nie wskazało istotnych pozostałych problemów.
Archiwum: `.repo-backups/thesis-reviews/2026-12-14-architecture-complete/`.
Na poprawionej, niezmienianej wersji V2 wykonano odłożone lokalne kontrole tekstu
całego Architecture wraz z podpisami (2189 słów), z korpusem rozszerzonym
o cytowane źródła LVS i RFC 2003. Trzy części AI mają pełne pokrycie;
wyniki narzędzi są sprzeczne i nie służyły do zmieniania prozy.
QuillBot sprawdził 2.1 (425 słów, etykieta 5% „of text is likely AI”),
po czym wymagane logowanie uniemożliwiło skany pozostałych części.
Nie obchodzono ograniczenia. Artefakty:
`.repo-backups/thesis-detectors/architecture-complete-2026-12-14/`.

## Uzgodniona kolejność i proponowana objętość

Kolejność zaakceptowana przez autora. Liczby stron są wstępną propozycją,
obejmującą grafiki, tabele i przykłady wewnątrz rozdziałów.

| Rozdział | Propozycja stron |
| --- | ---: |
| 1. Wstęp | 3 |
| 2. Architektura systemu | 6 |
| 3. Silnik symulacji zdarzeń dyskretnych | 5 |
| 4. Model sieci i TCP | 11 |
| 5. Model hosta | 3 |
| 6. Load balancer i control plane | 7 |
| 7. Scenariusze i język konfiguracji | 6 |
| 8. Frontend i komunikacja | 3 |
| 9. Metryki i przechowywanie wyników | 5 |
| 10. Testy i ocena działania | 7 |
| 11. Profilowanie i optymalizacja | 7 |
| 12. Podsumowanie i dalszy rozwój | 3 |
| **Treść rozdziałów łącznie** | **66** |

Po dodaniu stron wstępnych, spisu treści i bibliografii przewidujemy około
70–80 stron całości. To szacunek planistyczny; rzeczywistą objętość ocenimy
w szablonie LaTeX. Ewentualne obszerne listingi i pełne tabele pomiarów mogą
stanowić załączniki poza tym budżetem.

Poniższe bloki rozwijają zakres uzgodnionych rozdziałów. Ochrona backendów
należy do rozdziału 6, a gotowość backendów i losowość do architektury.
Nie stanowią dodatkowych rozdziałów ponad powyższą listę.

## Blok otwierający część realizacyjną: środowisko i architektura systemu

Po celu i założeniach pracy przedstawić elementy aplikacji, modelowaną
topologię i powody przyjętego podziału. Uruchomienie środowiska opisać krótko;
szczegóły mechanizmów rozwijać w kolejnych blokach.

1. **Podział systemu.** Frontend React/TypeScript, backend Go z silnikiem DES
   i PostgreSQL jako warstwa trwałego przechowywania wyników. Na jednym
   diagramie pokazać komunikację, właściciela stanu symulacji i osobny zapis.
2. **Model eksperymentu.** X klientów, jeden LB i Y backendów, połączenia TCP,
   kierunkowe łącza oraz wspólne zasoby wejścia i wyjścia. Wyjaśnić role
   generatora ruchu, nadawcy i odbiorcy TCP oraz balancera przekazującego
   pakiety. Payload pozostaje strumieniem bajtów bez modelu aplikacji.
3. **Trzy tryby forwardingu.** `nat`, `dsr` i `tunnel` (IPIP). Na tej samej
   małej topologii pokazać drogę danych i ACK: NAT prowadzi oba kierunki
   przez LB, a DSR i tunnel kierują odpowiedzi TCP bezpośrednio do klienta.
   Wyjaśnić dodatkowy nagłówek tunelu i pominięte zasoby LB na drodze powrotnej.
   Zdanie „cały ruch przechodzi przez LB” ograniczyć do właściwego trybu.
4. **Granice odpowiedzialności.** Silnik porządkuje zdarzenia; sieć i hosty
   modelują zasoby; TCP obsługuje transport; klient wytwarza obciążenie;
   algorytm LB wybiera backend; control plane zmienia wagi. Kontrakty,
   prezentacja i zapis wyników odczytują stan przez ustalone granice.
5. **Dlaczego taki podział.** Jeden właściciel zmiennego świata pozwala
   kontrolować kolejność bez blokad między zdarzeniami modelu. Oddzielenie
   generatora od TCP, algorytmu od kontrolera oraz modelu od HTTP/SQL pozwala
   zmieniać polityki i uruchamiać ten sam eksperyment z UI lub CLI.
   Wyjaśnić zależności na diagramie, bez katalogowania wszystkich folderów.
6. **Uruchomienie środowiska.** Wymagania, kontenery Docker i polecenie
   `docker compose up --build`. Wyjaśnić role trzech usług: frontend, backend
   i PostgreSQL, ich połączenia oraz trwały wolumen danych. Podać krótki
   przebieg: uruchomienie → otwarcie interfejsu → załadowanie scenariusza.
7. **Powtarzalne środowisko eksperymentu.** Zapisywać wersję kodu, scenariusz,
   seed i ustawienia wykonania. Przy pomiarach wydajności podać sprzęt oraz
   sposób uruchomienia, w tym obecność kontenerów i ustawienia runtime.

Planowane grafiki: komponenty i ich odpowiedzialności oraz trzy warianty
drogi DATA/ACK. Pełne instrukcje administracyjne pozostawić w dokumentacji
repozytorium; w pracy zachować minimum potrzebne do odtworzenia działania.

Źródła do opracowania: [Docker Compose](../compose.yaml),
[uruchomienie projektu](../README.md#run-with-docker-compose),
[tryby forwardingu](../visualizer/docs/language/shared-lb-limits.md#forwarding-modes).

### Plan opracowania Architecture — ustalenia 2026-12-13

Rozdział jest w opracowaniu; podsekcje 2.1 i 2.2 mają już tekst
w `thesis.tex` i edytowalne figury. Celem jest spójne
wyjaśnienie architektury z ilustracjami o jakości publikacyjnej. Orientacyjne
6 stron obejmuje grafiki; ocenimy ten budżet w uczelnianym szablonie,
zachowując czytelność tekstu i podpisów.

Proponowana kolejność opisu, z angielskimi tytułami roboczymi:

1. **System Overview and Deployment.** Jakie części tworzą aplikację,
   jak ją uruchomić i jak łączą się frontend, usługa Go i PostgreSQL.
   Rozróżnić backend aplikacji od backendów modelowanych w eksperymencie.
2. **Experiment Model and Forwarding Modes.** Klienci, jeden LB, backendy,
   kierunkowe łącza i współdzielone zasoby; następnie NAT, DSR i IPIP
   na tej samej małej topologii. Wskazać jawne elementy modelu i abstrakcje.
3. **Responsibilities and State Ownership.** Kto zmienia świat symulacji,
   co należy do TCP, hosta, sieci, algorytmu LB i kontrolera oraz jak
   prezentacja i zapis otrzymują dane. Krótka mapa granic odpowiedzialności,
   bez opisu wewnętrznych algorytmów i szczegółowego działania mechanizmów.
4. **Backend Readiness and Availability.** Dostępność fizyczna, stan
   administracyjny i zdrowie obserwowane przez LB; wpływ na nowe przydziały
   oraz istniejące połączenia, zgodnie z poniższym planem tej podsekcji.
5. **Controlled Randomness and Reproducibility.** Profile, seed, osobne
   strumienie według zasobu i zjawiska oraz warunki powtórzenia eksperymentu.
   Użyć konkretnych przykładów z poniższej podsekcji o losowości.

Rozdział ma wyjaśnić zależności i decyzje projektowe. Szczegółowy porządek
zdarzeń pozostaje w rozdziale DES; mechanizmy TCP, kolejek i transmisji sond
w rozdziale sieci; CPU w modelu hosta; algorytmy i polityki wag w rozdziale
LB/control plane. Kontrakty, język, komunikacja UI i buforowanie SQL mają
własne rozdziały. Tutaj przedstawić ich role i połączenia, z odsyłaczami.

**Uproszczenie opisu wykonania — ustalenie 2026-12-13:** główny model
przedstawiać jako sekwencyjną pracę na jednym rdzeniu: w danej chwili kod
modelu wykonuje najwyżej jeden rdzeń procesora. To intuicyjny opis jednej
gorutyny będącej właścicielem świata, bez wykładu o mapowaniu G:M:N.
Wystarczy krótkie doprecyzowanie, że wykonanie może przemieszczać się między
rdzeniami; nie oznacza to przypięcia do konkretnego rdzenia ani ograniczenia
całej aplikacji do jednego rdzenia. Komunikacja, zapis wyników i zadania
runtime mogą działać równolegle. Do ogólnego powiązania rdzenia, bufora
i workera zapisu wykorzystać ilustrację z 2.1. Oddzielić rzeczywisty rdzeń
wykonujący program od wirtualnych rdzeni CPU hostów modelowanych przez DES.

**Zawężony zakres 2.3 — ustalenie 2026-12-13.** Ta podsekcja ma stanowić
krótkie wprowadzenie architektoniczne do późniejszych rozdziałów: celować
w około 300 słów jako miękki limit, orientacyjnie najwyżej jedna strona.
Wskazać pojedynczego właściciela zmiennego świata, role głównych części oraz
granicę między modelem a komunikacją i zapisem odłączonych danych.
Nie powtarzać przepływów HTTP/WS ani historii z 2.1. Wystarczą krótkie
odwołania do istniejącej ilustracji, bez obowiązkowej nowej grafiki.
Jeśli własność stanu i granica rdzeń/I/O wymagają osobnego wyjaśnienia,
dodać małą grafikę pokazującą te zależności. Ma uzupełniać schemat z 2.1
i ułatwiać zrozumienie architektury, bez powtarzania komunikacji HTTP/WS
ani szczegółów implementacyjnych silnika.

Geneza sekwencyjnego wykonania zajmie tu 2–3 zdania: wcześniejszy prototyp
wiązał postęp modelu z wykonaniem gorutyn i czasem rzeczywistym; DES daje
jawną kolejność i czas wirtualny. Szczegóły schedulera, starvation,
contention, timeoutów i przypadku około 50 tys. klientów rozwinąć w rozdziale
o silniku. Kolejka zdarzeń, mechanizmy TCP, CPU i zapis partiami pozostają
w swoich rozdziałach. Wyjaśnić tutaj role i granice, a nie całą implementację.

#### Plan grafik

Punktem odniesienia jest klarowność ilustracji w
[*Attention Is All You Need*, figury 1–2](https://arxiv.org/pdf/1706.03762):
czytelna hierarchia, konsekwentne symbole i widoczny przepływ.
Projektujemy własne kompozycje odpowiadające naszemu systemowi.

| Grafika robocza | Co ma wyjaśnić | Proponowana forma |
| --- | --- | --- |
| A. System overview | Granice aplikacji, właściciel świata i osobna droga zapisu | Warstwowa kompozycja z modułami wewnątrz usługi Go; opisane połączenia HTTP/WS i droga danych do PostgreSQL |
| B. Experiment topology | X klientów, jeden LB, Y backendów i miejsca współdzielenia zasobów | Mała topologia z powiększeniem zasobów przy LB; ingress/egress oznaczone jako logiczne zasoby modelu, bez sugerowania dodatkowego symulowanego routera |
| C. Forwarding modes | Różnica drogi DATA i odpowiedzi TCP | Trzy wyrównane panele NAT/DSR/IPIP z tą samą topologią, rozróżnionymi kierunkami i oznaczeniem koperty tunelu |
| D. Backend readiness | Dlaczego fizyczny powrót nie oznacza natychmiastowego nowego przydziału | Wspólna oś czasu: stan fizyczny, obserwowane zdrowie, active/drain i dopuszczenie nowych połączeń |
| E. Controlled randomness | Co zmienia losowanie przy tej samej zadanej średniej i czym różnią się straty niezależne od seryjnych | Zestaw krótkich przebiegów na wspólnych osiach, z opisem parametrów i wyraźnym oznaczeniem przykładu ilustracyjnego |

To wstępna lista pięciu kompozycji, nie obowiązek wypełnienia stron
rysunkami. Przed rysowaniem każda otrzymuje jedno pytanie czytelnika,
główny wniosek, szkic układu i listę elementów do sprawdzenia w kodzie.
Nie zastępować tej pracy automatycznym schematem blokowym ani mapą folderów.
Duże figury dzielić na powiązane panele zamiast zagęszczać etykiety.

Wymagania wykonania:

- Edytowalne źródła i wektorowy eksport do PDF; spójna typografia,
  nazewnictwo, grubość linii, groty i niewielka paleta o stałym znaczeniu.
- Hierarchia pokazana przez położenie, grupowanie i zagnieżdżenie; kolor
  uzupełnia etykiety i styl linii. Rysunki muszą działać także w szarości.
- Krótkie, angielskie etykiety, czytelne w docelowym rozmiarze strony;
  kontrolować odstępy, przecięcia strzałek i ucięcia po kompilacji.
- Każda strzałka ma określone znaczenie: droga pakietu, komunikacja
  aplikacji albo przekazanie danych do zapisu. Rozróżnić te relacje legendą.
- Podpis wyjaśnia widoczną zależność oraz istotne założenie; tekst prowadzi
  czytelnika przez rysunek i odwołuje się do jego oznaczeń.
- Ilustracje sprawdzać względem kodu i kontraktów. Dane przykładowe
  oznaczać jako ilustracyjne; faktyczne pomiary wiązać z artefaktami.

#### Kolejność pracy i bramki jakości

1. Dopracować zakres podsekcji i pytania, na które mają odpowiadać figury.
   Przygotować mapę źródeł: kod, testy, kontrakty i dokumentacja.
2. Pisać małymi fragmentami, wraz ze szkicem odpowiedniej ilustracji.
   Aktualizacja autora z 2026-12-13: **pięć niezależnych review odłożyć do
   ukończenia sekcji Architecture**, zamiast uruchamiać je po każdej
   mniejszej zmianie tekstu, grafiki lub podpisu. Reviewerzy dostają tę samą
   zapisaną wersję.
   Bez dziedziczenia rozmowy autora ani uwag pozostałych reviewerów;
   każdy sprawdza zmianę z kontekstem rozdziału i materiałami źródłowymi.
3. Review obejmuje prawdziwość opisu, zgodność strzałek i granic z kodem,
   nazewnictwo, kompletność podpisów, czytelność oraz zbędne powtórzenia.
   Scalić uwagi, rozstrzygnąć sprzeczności dowodami i wprowadzić poprawki.
   Bieżące poprawki sprawdzać w skompilowanym PDF; pełny cykl ocen wraca
   po ukończeniu sekcji. Zakończyć na konkretnej sprawdzonej wersji.
4. Po ukończeniu rozdziału wykonać dodatkową, całościową kontrolę tekstu
   i kompletu ilustracji, aby sprawdzić spójność między podsekcjami.
   **Cały końcowy Architecture**, łącznie z podpisami grafik, sprawdzić
   w QuillBot, Binoculars, Binoculars-CPU, Fast-DetectGPT, CopySpotter
   i text-matcher. Aktualizacja autora z 2026-12-13: detektory uruchomić
   **dopiero po ukończeniu Architecture**, bez skanowania pojedynczych
   zmian w trakcie pisania. Zachować wcześniejsze raporty jako historyczne.
5. Zachować wersję i skrót wejścia, pokrycie tokenów, ustawienia i surowe
   wyniki. Korpus podobieństw dobrać do źródeł rozdziału i opisać manifestem;
   nie ograniczać go automatycznie do sześciu źródeł z Introduction.
   Stosować dotychczasowe zasady interpretacji i raportowania przeszkód
   ze [stylu pracy](thesis-style.md#lokalny-zestaw-pięciu-narzędzi).
6. Skompilować PDF, obejrzeć każdą figurę w docelowej skali i sprawdzić
   odsyłacze, podpisy oraz podział stron. Przekazać całość autorowi do review.
   Dalsze poprawki ponownie uruchamiają odpowiednie kontrole.

### Model gotowości i dostępności backendów

Podsekcja architektury na początku pracy: stan backendu i warunki jego
dopuszczenia do nowych połączeń. Mechanikę wysyłania sond pozostawić
w części o modelu sieci.

1. **Trzy niezależne aspekty.** Dostępność fizyczna, stan administracyjny
   active/drain oraz zdrowie obserwowane przez LB. Backend może fizycznie
   działać, ale pozostawać w drain albo nadal czekać na potwierdzenie powrotu.
   LB nie odczytuje zdalnej awarii natychmiast z rzeczywistego stanu backendu.
2. **Warunki nowego przydziału.** Wyjaśnić, jak obserwowane zdrowie, zgoda
   administracyjna, zastosowana waga i limit mapowań wpływają na wybór backendu.
   Powiązać te reguły z algorytmem LB oraz etapem stosowania wag kontrolera.
3. **Przejścia i istniejące połączenia.** Awaria, powrót, drain oraz usunięcie
   backendu to różne operacje. Opisać ich wpływ na lokalny stan, mapowania LB
   i dalsze retransmisje klienta. Drain zachowuje istniejące mapowania;
   utrata zdrowia ani zmiana wag nie migrują aktywnego strumienia TCP.

Planowany przykład: awaria → późniejsze wykrycie przez sondy → fizyczny
powrót → potwierdzenie zdrowia → ponowne dopuszczenie nowych połączeń,
z zaznaczeniem niezależnego drain. Mechanizm pomiaru opisać przez odwołanie
do health checks w części o sieci, bez powtarzania ich całego przebiegu.
Źródło: [dostępność backendów](../visualizer/docs/language/backend-availability.md).

### Kontrolowana losowość i generowanie obciążenia

Podsekcja architektury wyjaśniająca wspólny mechanizm losowości modelu
eksperymentu, z przykładami powiązań rozkładów.

1. **Co może się zmieniać losowo.** Obciążenie klientów, koszt obsługi pakietu,
   propagacja, dostępne pasmo, straty i duplikowanie. Oddzielić niezależne
   losowania od procesów opisujących utrzymujące się stany warunków sieci.
2. **Rozkłady i próbkowanie.** Na kilku reprezentatywnych przykładach wyjaśnić
   rolę parametrów, jednostek i ograniczeń wyniku oraz moment losowania.
   Unikać pełnego podręcznika statystyki i opisywania każdego rozkładu osobno.
3. **Powtarzalność.** Seed i odrębne strumienie według zasobu oraz zjawiska;
   przygotowanie samplerów przed startem i losowania podczas wykonania.
   Powiązać profile z konfiguracją zmienną w czasie i seriami eksperymentów.

Ilustracja architektury — uzgodnienie z 2026-12-14: figura 5(a) przedstawia
sampler pomiędzy profilem a właściwością modelu, z oddzielnym generatorem;
5(b) pokazuje rozkład t-Studenta i rzeczywiste próbki z implementacji.
Ustalenie autora z 2026-12-14: pokazywać właściwą, znormalizowaną gęstość
z osią Y w `1/µs`, tak aby pole pod krzywą na zadanym przedziale wynosiło 1;
nie skalować wysokości szczytu do jedynki.
Wzory i dokładniejsze opisy samplerów opracować później. Dodatkowe
porównania stałego i losowego kosztu oraz strat niezależnych i seryjnych
pozostawić do szczegółowego modelu hosta/sieci i ewaluacji. Oznaczyć
przykłady ilustracyjne; wnioski o wynikach oprzeć na rzeczywistych przebiegach.

**Do późniejszego opisu samplerów — ustalenie autora z 2026-12-14:**
wyjaśnić, że `min` i `max` są parametrami profilu, a zakres 0–20 µs na
figurze 5 jest jedynie przykładem. Pokazać t-Studenta z zakresem `[1, 100)` µs:
dolna granica jest włączona, górna wyłączona. Rozróżnić matematyczny rozkład
bez skończonych granic od jego wersji warunkowej, obciętej do zadanego
przedziału. To obcięcie rozkładu, nie przycinanie każdego wyniku do najbliższej
granicy ani skalowanie całej krzywej do nowego zakresu; może zmienić średnią,
wariancję i symetrię względem parametrów rozkładu wyjściowego. Granice są
stałe w wybranym profilu; oś czasu może przełączyć zasób na inny profil.
Wprowadzić te szczegóły wraz z późniejszymi wzorami i przykładami, bez
rozbudowy obecnego architektonicznego opisu 2.5.

Źródła: [losowość](../simulator/internal/randomness/docs.md),
[warunki sieciowe](../visualizer/docs/language/random-network-conditions.md).

## Blok: uzasadnienie wyboru symulacji zdarzeń dyskretnych

**Aktualizacja autora z 2026-12-14:** zatwierdzono rozpoczęcie od podsekcji
3.1 „Discrete Events and Virtual Time”. Poniższe wcześniejsze notatki o
genezie i ograniczeniach pozostają materiałem dla późniejszych podsekcji;
nie wyznaczają już kolejności rozdziału.

Aktualny plan rozdziału (objętość do oceny po ukończeniu składu):

1. **3.1 — Discrete Events and Virtual Time.** Idea DES, kolejki i zdarzenia,
   przejście od 5 do 200 ms bez rzeczywistego oczekiwania, rozdzielenie czasu
   modelu od wykonania. Wektorowa ilustracja tego samego przebiegu na dwóch
   hipotetycznych maszynach. Warunki powtarzalności i jawne modelowanie
   czasu obsługi, bez szczegółów struktur silnika.
2. **3.2 — From Concurrent Execution to Discrete-Event Simulation.** Geneza
   prototypu, gorutyny i kanały, ograniczenia rzeczywistych timerów oraz
   współdzielonego stanu; historyczne dowody i granice obserwacji autora.
3. **3.3 — Event Processing and Deterministic Ordering.** Pętla zdarzeń,
   czas, priorytet fazy i kolejność zaplanowania, przykład krok po kroku.
4. **3.4 — Event Storage and Scheduling Operations.** Kopiec indeksów,
   sloty, generacje uchwytów, planowanie, anulowanie i przestawianie RTO.
   Ustalenie autora: tutaj wyjaśnić min-heap zaimplementowany na tablicy
   indeksów do slotów zdarzeń. Uzasadnić naturalny wybór tej implementacji
   kolejki priorytetowej: silnik wielokrotnie dodaje przyszłe zdarzenia
   i pobiera najbliższe, więc potrzebuje sprawnego utrzymywania minimum.
   Powiązać opis z regułą z 3.3: klucz porównania obejmuje kolejno czas
   zdarzenia, priorytet fazy i kolejność zaplanowania. Pierwszeństwo
   konfiguracji przed granicami zasobów i zwykłą pracą rozstrzyga remis
   czasu; nie pozwala późniejszej konfiguracji wyprzedzić wcześniejszego
   pakietu. Pokazać ten klucz również na grafice kopca.
   Odczyt minimum ma koszt O(1), a dodanie i usunięcie minimum wymagają
   O(log n) pracy kopca, gdzie n to liczba oczekujących zdarzeń.
   Anulowanie dowolnego zdarzenia również wymaga O(log n) naprawy kopca,
   ponieważ uchwyt i zapisany indeks pozwalają od razu znaleźć jego pozycję.
   Nie utożsamiać kopca z całkowicie posortowaną tablicą: gwarantuje minimum
   w korzeniu i porządek rodzic–dzieci. Pokazać usunięcie korzenia i zastąpienie go
   ostatnim elementem, anulowanie zdarzenia z dowolnej pozycji oraz naprawę
   korzenia metodą Floyda (przesuwanie wcześniejszych dzieci w górę, potem
   osadzenie zastępującego elementu przez przesunięcie w górę). Rozróżnić tę
   operację od inicjalnego budowania kopca metodą Floyda. W 3.1 pozostawić
   opis koncepcyjny; wyniki pomiarów tej optymalizacji rozwinąć w rozdziale
   o profilowaniu i wydajności.
5. **3.5 — Dispatching Events to Model Components.** Odbiorcy i lokalne
   rodzaje zdarzeń; wywołanie `HandleEvent` oraz lokalny `switch`, bez
   nieprawdziwego założenia o jednym centralnym rejestrze siedmiu funkcji.
   **Skorygowane ustalenie autora z 2026-12-15:** około 300 słów i mały
   schemat; pięć niezależnych review tej samej wersji → synteza i poprawki
   → kontrola poprawionych twierdzeń → kompilacja i kontrola PDF → review
   autora. Teraz bez detektorów AI i podobieństwa; wcześniejszy wyjątek
   dla 3.5 został wycofany. Kontrole wykonać dopiero po ukończeniu 3.6.
6. **3.6 — Limitations and Parallel Execution.** Sekwencyjny wykonawca modelu,
   granice sprzętowe i PDES jako przyszła rozbudowa; synchronizacja,
   komunikacja, podział pracy i możliwe koszty cache/blokad. Nie przedstawiać
   tych kosztów jako własnych pomiarów PDES ani nieuniknionej cechy każdego PDES.
   To ostatnia planowana podsekcja rozdziału 3. Po jej napisaniu i pięciu
   niezależnych review oraz poprawkach uruchomić kontrole AI i podobieństwa
   dla całego końcowego tekstu rozdziału DES (3.1–3.6 wraz z podpisami):
   QuillBot i uzgodniony lokalny zestaw pięciu narzędzi. Zachować raporty,
   zakres, SHA-256 i wersje narzędzi zgodnie z thesis-style.md.

Podsekcja 3.1 jest napisana: około 440 słów tekstu głównego na stronach 17–18,
przypis z warunkami pomiaru oraz wektorowa figura 6 na stronie 18.
Zapisana wersja V1 przeszła pięć niezależnych
review; wszystkie zakończyły się PASS, z opcjonalnymi uwagami P5. W V2
doprecyzowano początek czasu obsługi CPU, znaczenie czasu wirtualnego,
odniesienie do modelu oraz brak stałego przelicznika narzuconego przez DES.
Zgodnie z dodatkową uwagą autora zwiększono odstęp pomiędzy częścią wirtualną
a rzeczywistymi osiami czasu o 7 mm. PDF przebudowano i sprawdzono wizualnie;
końcowy log nie zawiera brakujących odsyłaczy ani przepełnień wierszy.
Kolejna korekta autora: rzeczywiste czasy B/C na szybszej maszynie wynoszą
6/15 µs, a na wolniejszej 18/45 µs (3×). Wersja V3 zachowuje skalę osi
i odstęp paneli; zmieniono jedynie punkty i etykiety, ponownie sprawdzając PDF.
Kolejna rozbudowa pokazuje również wykonanie wolniejsze od czasu rzeczywistego:
syntetyczny przebieg 100 tys. zestawionych klientów / 100 backendów na Ryzen
9 9950X3D. Odcinek 0,9–1,9 ms wirtualnego zajął średnio 425 ms rzeczywistych
(trzy świeże procesy, zakres 407–445 ms), przy 1,6 mln zdarzeń i po jednym
DATA+ACK na klienta. Setup i handshake są poza pomiarem; łącza 8 Pbit/s,
zerowy czas podróży i 1 ns modelowanej obsługi CPU są jawnie syntetyczne.
Wersja V4 z pomiarem przeszła osobne pięć niezależnych review (wszystkie PASS).
Końcowy skład V7 usuwa niejasne „those events” i samotną końcówkę akapitu.
Dane, dokładna konfiguracja, kod pomocniczy, binarium i trzy wyniki:
`.repo-backups/thesis-reviews/2026-12-14-discrete-events/slow-execution/`.
Detektory AI i narzędzia podobieństwa pozostają odłożone do ukończenia
całego rozdziału 3. Artefakty tego etapu:
`.repo-backups/thesis-reviews/2026-12-14-discrete-events/`.

Podsekcja 3.2 „From Concurrent Execution to Discrete-Event Simulation” jest
napisana: około 400 słów (411 po późniejszym doprecyzowaniu), strony 19–20 oraz
figura 7 na stronie 20. Opis oparto na historycznej rewizji `57d81352c6b4`
i migracji `d4120abd8e96`: nieblokujące przekazanie do niegotowego backendu,
wspólny mutex trzymany podczas odpowiedzi, rzeczywiste timery, możliwe
usprawnienia prototypu oraz wybór jawnego czasu i jednego właściciela stanu.
Nie wyprowadza z kodu formalnego starvation ani pomiaru dla 50 tys. klientów.
Pięć niezależnych review wersji V2 zakończyło się PASS. W V5 zastosowano
ostrożniejsze „could improve” i uproszczono podpis. Odwołanie do następnej
podsekcji domyka teraz napisany opis pętli zdarzeń w 3.3.
Po uwagach autora zwiększono odstęp paneli, a potem przeprojektowano panel
(a): większe odstępy torów, krótsze etykiety, czytelna nieudana próba wysłania
i oddzielone oczekiwanie na ACK. Następna uwaga autora zmieniła panel (a)
na wykres stanów wzorowany na figurze 4: zdrowy backend i wyłączone straty,
gorutyna oczekująca na wykonanie przed odbiorem, odrzucenie DATA przy próbie
przekazania, późniejsze wejście w odbiór oraz rzeczywisty timeout klienta.
Tekst V8 mówi o możliwym opóźnieniu obsługi; nie przypisuje Go formalnego
starvation ani gwarancji terminów wynikającej z preempcji. Osobna końcowa
kontrola merytoryczna i wizualna V8 zakończyła się PASS.
PDF na etapie 3.2 miał 40 stron; źródła, historyczne
kopie kodu i raporty są w
`.repo-backups/thesis-reviews/2026-12-14-concurrent-prototype/`.
Kontrole AI/podobieństwa nadal dopiero po całym rozdziale DES.

Podsekcja 3.3 „Event Processing and Deterministic Ordering” jest napisana:
około 530 słów, pseudokod i wektorowa figura 8 na stronach 21–23. Wyjaśnia
klucze czasu, priorytetu i kolejności zaplanowania, wykonanie handlera,
zdarzenia z zerowym opóźnieniem, granice `RunUntil` i budżet wykonania.
Przykład pokazuje stan przed i po jednym zdarzeniu, nie fizyczny heap ani
zakończone wywołanie przez cały timestamp. Ograniczenia priorytetów dotyczą
zdarzeń oczekujących; nie deklarujemy nieodwracalnych globalnych faz.
Kopiec, sloty i uchwyty pozostają do 3.4, lokalny dispatch do 3.5.
Pięć niezależnych review zapisanej V2: cztery PASS i jedna uwaga P4 o tym,
że wybór następnego czasu wynika z klucza zdarzenia, nie z samego zegara.
Poprawkę uwzględniono w V3; nie zmienia ona przykładu ani pseudokodu.
Końcowy przegląd V3: PASS, ze sprawdzeniem obu stron PDF.
Aktualny PDF ma 44 strony. Źródła i zapisane wersje:
`.repo-backups/thesis-reviews/2026-12-14-event-processing/`.
Detektory AI/podobieństwa nadal odłożone do ukończenia rozdziału 3.

Kolejne doprecyzowanie autora zrealizowano w V5: trzy priorytety wyjaśniono przy ich
wprowadzeniu. Zmiany konfiguracji stosują zaplanowany stan scenariusza;
zmiany warunków zasobu obejmują np. nową próbkę dostępnego pasma;
zwykła praca obejmuje dostarczenie pakietu, zakończenie obsługi CPU i timer TCP.
Niejasne „resource boundaries” zastąpiono opisem „scheduled changes in resource
conditions”, a na grafice krótszym „Resource change”. Przykład 10 ms / zmiana
100 → 60 Mbit/s pokazuje pierwszeństwo nowej próbki przed startem transmisji,
z zachowaniem wcześniejszych warunków trwającej transmisji. W 3.4 rozwinąć
realizację tych priorytetów przez kolejkę, zamiast odkładać tam ich definicje.
Dodano też krótkie uzasadnienie odrzucania rekurencyjnego `RunUntil`: handler
ma zakończyć pracę przed rozpoczęciem następnego zdarzenia z kolejki.
Kolejna uwaga autora: przy budżecie zdarzeń zaznaczyć, że limit ustalamy
jawnie w konfiguracji wykonania i przechowujemy jako `uint64`.
Zrealizowano w V6. Pięć niezależnych review doprecyzowań V5 oraz pięć
wąskich kontroli końcowej zmiany V6 zakończyło się PASS. PDF nadal ma
42 strony, sekcja zajmuje 21–22; finalny tekst i grafika są czytelne.
Detektory AI/podobieństwa pozostają odłożone, bez commita.

Uwaga autora z 2026-12-15: batchowanie wyjaśnić intuicyjnie jako powrót
z maksymalnie 4096 zdarzeń do runnera, czyli warstwy koordynującej wykonanie.
Runner może sprawdzić Stop/anulowanie i obsłużyć zadania raportowania,
gdy nadejdzie ich termin. Przykłady: okresowy snapshot po upływie 100 ms
rzeczywistych oraz próbka metryk po obsłużeniu zdarzeń z 1 s wirtualnej.
Zaznaczyć zachowanie stanu, kolejki i zegara między paczkami oraz bieżące
aktualizowanie liczników przez operacje modelu. Nie utożsamiać tej warstwy
z modułem control plane dobierającym wagi backendów.
Opis zrealizowano; wcześniejszy akapit o limicie przeniesiono przed
pseudokod, aby zachować dwustronicowy układ bez zmniejszania tekstu lub grafiki.
Kod modelu pozostaje bez zmian. Materiały:
`.repo-backups/thesis-reviews/2026-12-15-execution-batches/`.
Pięć review tej samej V2: cztery PASS i jedna uwaga P3 o możliwości
pominięcia próbki przy przeciążeniu zapisu. Poprawiona V3 opisuje pełny
timestamp jako warunek zebrania próbki, bez gwarancji jej zebrania.
Końcowa kontrola poprawki i obu stron PDF: PASS. PDF ma nadal 42 strony.

Autor zatwierdził drugi z dwóch niezależnych kierunków redesignu figury 8:
warunkową hierarchię „time → phase → scheduling order”, z wyraźnym
zastosowaniem drugiego i trzeciego kryterium wyłącznie przy remisie.
Dodać krótkie cele faz, definicję numeru zaplanowania oraz wyraźne zegary
„Virtual clock: now = 8 ms” i „Virtual clock: now = 10 ms”. Zachować
układ przed/po jednym kroku. Przykład obejmuje A/10/config/5,
B/10/resource/2, C/10/ordinary/1, D/10/ordinary/4, E/12/config/3:
E pokazuje pierwszeństwo czasu nad fazą, A pierwszeństwo fazy nad numerem,
a C/D rozstrzygnięcie remisu numerem. Po wykonaniu A pozostałe B--E
czekają z niezmienionymi kluczami. Dostosować tekst i podpis do pięciu
zdarzeń; nadal nie przedstawiać tabel jako fizycznego heapa ani wyniku
pełnego wywołania `RunUntil(10 ms)`.
Redesign zrealizowano jako wektorowy TikZ; po kolejnej uwadze autora pole
ma 15 × 12,2 cm, z większymi odstępami, wyrównaną numeracją i strzałkami
jednego stylu oraz długości 7 mm. Rysunek jest
na stronie 22, a dalszy pseudokod i opis wykonania na 23. Nie zmieniano
kodu modelu. Pełny PDF ma 44 strony. Materiały:
`.repo-backups/thesis-reviews/2026-12-15-event-figure-redesign/`.
Kolejna uwaga autora: zwiększyć odstępy, ustawić numery 1/2/3 w jednej
pionowej osi i stosować jednolity styl strzałek. Zrealizować to bez
zmiany pięciu kluczy przykładu. Zrealizowano w V2. Doprecyzowanie z review:
przeplanowanie zdarzenia również nadaje nowy numer kolejności; uwzględniono
to w treści, podpisie i objaśnieniu na rysunku.
Pięć niezależnych review V1 oraz pięć kontroli finalnej V2 zakończone.
Jedna wspólna uwaga o przeplanowaniu poprawiona; wszystkie końcowe
kontrole V2: PASS. PDF przebudowany i sprawdzony w kolorze oraz szarości.
Bez detektorów AI i commita.

Podsekcja 3.4 „Event Storage and Scheduling Operations” jest napisana:
około 610 słów po angielsku, tekst na stronach 23–25, miniilustracja
generacji (figura 9) na 24 i dwupanelowa figura 10 na 26.
Opis obejmuje naturalny wybór min-heapa, koszty operacji kopca, indeksy
i bufor slotów, odwrócony `heapIndex`, generacje uchwytów, anulowanie,
przeplanowanie RTO oraz metodę Floyda. Wyjątki obejmują wzrost tablic,
koszt pracy odbiorców, wyczerpanie generacji i horyzont symulacji.
Ilustracja używa osobno indeksów slotów i niezależnego przykładu czasów,
z zaznaczoną pojęciową dziurą po usunięciu korzenia. Podstawa nazwy
metody została sprawdzona w slajdzie 27 wykładu Sedgewicka i Wayne'a
(Princeton, COS 226, Spring 2014); dodano odnośnik w bibliografii.
Pełny PDF ma 46 stron. Materiały i zapisane wersje:
`.repo-backups/thesis-reviews/2026-12-15-event-storage/`.
Kontrole AI/podobieństwa nadal odłożone do ukończenia całego rozdziału DES.
Pięć niezależnych review tej samej V5 zakończone: cztery PASS i jedna
uwaga P5 o rozwinięciu skrótu RTO. Poprawiona V6 wprowadza pełne
„retransmission timeout (RTO) event”; pozostała treść i grafika bez zmian.
Końcowy build ma 46 stron i nie zgłasza brakujących odsyłaczy ani przepełnień.
Końcowy przegląd poprawki i PDF w V6: PASS. Bez commita.
V8 po dalszej uwadze autora: pogrubione rozróżnienie kopca samych indeksów
i osobnego bufora rekordów, jawny cel wydajnościowy oraz odsyłacz do
planowanej analizy i pomiarów w rozdziale 11. Przy pisaniu tego rozdziału
rozwinąć koszt przesuwania indeksów i ponownego używania slotów,
z zastrzeżeniem okazjonalnego wzrostu buforów. Pięć niezależnych wąskich
review V7 i kontrola poprawionego odsyłacza w V8; skład pozostaje na
stronach 23–25, cały PDF 46 stron. Bez AI i commita.
Późniejsze objaśnienie autora: osobny akapit z sekwencją A → zwolniony
slot 7 → B w tym samym slocie z nową generacją → odrzucony `Cancel(A)`.
Wyraźnie przypisać zwolnienie slotu silnikowi przed wywołaniem handlera,
a planowanie B handlerowi. Generacja chroni tożsamość zdarzenia również
bez równoległości; przykład nie sugeruje błędu normalnej obsługi TCP.
Dodano miniilustrację `event-generations.tex`; figura kopca ma teraz numer 10
i stronę 26. PDF nadal 46 stron. Wspólna wersja do pięciu niezależnych review:
`.repo-backups/thesis-reviews/2026-12-15-event-generations/v1/`.
Pięć końcowych niezależnych ocen V1: PASS, bez wymaganych poprawek.
Źródła i końcowy PDF zgodne; bez AI, zmian kodu modelu i commita.

Podsekcja 3.5 jest napisana: około 290 słów po angielsku, cały tekst
i kompaktowy diagram (figura 11) na stronie 27. Odbiorca i lokalny rodzaj
zdarzenia prowadzą do `HandleEvent` oraz metody konkretnego komponentu;
przykład dotyczy timera RTO. Uwzględniono kontekst pakietu i discard oraz
architektoniczny powód migracji callbacków bez deklaracji zerowej alokacji.
Pomiary pozostają do rozdziału 11. Pełny PDF ma 48 stron. Wspólna V1
do pięciu niezależnych review:
`.repo-backups/thesis-reviews/2026-12-15-event-dispatch/v1/`.
Podsekcja 3.6 pozostaje do napisania; AI i podobieństwo dopiero po niej,
zgodnie z ostatnim poleceniem autora. Teraz bez detektorów i commita.
Pięć niezależnych review wspólnej V1 podsekcji 3.5 zakończyło się PASS,
bez znalezisk wymagających poprawek. Schemat i tekst sprawdzone z kodem,
w docelowym PDF i w szarości. Końcowy log nie zgłasza przepełnień ani
brakujących odsyłaczy; wersja końcowa nie zmieniła się po review.
Najnowszy dopisek autora w V2/V3: 45 lokalnych `EventKind` w modelu,
jeden dodatkowy rodzaj checkpointu w CLI oraz krótkie grupy komponentów.
Liczby dotyczą deklaracji produkcyjnych; powtarzające się nazwy nadawcy
i odbiorcy TCP liczyć oddzielnie. Pełny audyt źródeł i pięć niezależnych
wąskich review: PASS. Skrócenie podpisu w V3 zachowuje układ jednej strony
27 bez zmiany diagramu; końcowa kontrola PASS. Nadal bez AI i commita.

Podsekcja 3.6 jest napisana: około 290 słów na stronie 28, bez nowej grafiki.
Zamyka rozdział DES ograniczeniami sekwencyjnego wykonania i przyszłym PDES:
przyczynowość, konserwatywne bezpieczne postępy lub optymistyczny rollback,
możliwe koszty koordynacji i zależność od workloadu. Oddziela przyspieszanie
jednego przebiegu od przepustowości wielu niezależnych eksperymentów.
Pierwotne źródła: ns-3 Model Library3.44 sekcja21 i Jefferson1985 Virtual Time.
Wspólna V1 do pięciu niezależnych review:
`.repo-backups/thesis-reviews/2026-12-15-des-limitations/v1/`.
Po syntezie i poprawkach uruchomić uzgodniony komplet kontroli tekstu
całego rozdziału 3.1–3.6 wraz z podpisami. PDF nadal 48 stron, bez commita.
Pięć niezależnych review tej samej V1 podsekcji 3.6: PASS, bez poprawek.
Rozdział DES został zamrożony do kontroli tekstu: 2949 słów prozy,
sześć podpisów i dwa przypisy; wyłączenia (nagłówki, znaczniki cytowań,
bibliografia, wnętrza rysunków i pseudokod) jawnie opisane w manifeście.
QuillBot sprawdził wszystkie trzy części (0%/1%/0% etykiety narzędzia),
oba porównania podobieństw ukończono dla 13 publicznych i 15 własnych
dokumentów. Domyślny text-matcher: zero dopasowań; CopySpotter: ogólne
frazy po 4–5 słów. Lokalne modele AI ukończyły części 1–2: Binoculars
i CPU mają etykiety „human”; Fast-DetectGPT około 61,0% i 10,6% estymaty.
Część 3 pozostaje niewykonana: błąd pamięci, niedostępność WSL, następnie
kontrola zapasu pamięci Windows zatrzymała wariant przed wczytaniem modelu.
Nie zastępować braku wyniku zerem ani nie zmieniać tekstu pod detektory.
Zbiorczy raport: `.repo-backups/thesis-detectors/des-complete-2026-12-15/report.md`
i `.json`; wszystkie wcześniejsze artefakty zachować.

Proponowane miejsce: rozdział poświęcony modelowi czasu i architekturze silnika.
Na samo uzasadnienie wyboru przewidzieć orientacyjnie 2–3 strony wraz z grafiką.

Robocze podpunkty:

1. **Ograniczenia pierwotnego wykonania opartego na gorutynach i czasie
   rzeczywistym.** Pokazać, jak harmonogram Go, timery i gotowość odbiorców
   kanałów wpływały na wynik. Oprzeć opis na historycznej implementacji.
   Rozwinąć genezę rdzenia z podsekcji 2.3: contention wspólnego zasobu,
   długie oczekiwanie, timeouty i zaobserwowany spadek wydajności.
   Rozróżnić obserwację autora, pomiar i potwierdzoną przyczynę; uwzględnić
   możliwe usprawnienia przez lokalne struktury i mniejsze współdzielenie.

   **Obserwacje autora do rozwinięcia.** W prototypie z gorutynami, kanałami
   i czasem rzeczywistym duża liczba klientów (przykładowo około 50 tys.)
   oraz dostęp do wspólnego zasobu powodowały duży spadek wydajności,
   długie oczekiwanie na obsługę (opisywane jako starvation) i timeouty.
   Obserwowane zachowanie zależało silnie od harmonogramu wykonania.
   Przed publikacją zweryfikować historyczny kod i dostępne artefakty;
   50 tys. nie przedstawiać jako nowego pomiaru ani dowodu formalnego
   zagłodzenia bez danych. Wyjaśnić, że lokalne struktury mogły ograniczyć
   contention, a DES wybrano także dla kontroli kolejności i czasu modelu.
   To krytyka konkretnej architektury, a nie ogólnej przydatności gorutyn.
2. **Czas wirtualny i model DES.** Wyjaśnić stan obiektów, przyszłe zdarzenia
   oraz przechodzenie zegara do najbliższego zdarzenia bez odliczania pustego
   czasu rzeczywistego.
3. **Kontrola kolejności i powtarzalność.** Opisać porządek według czasu,
   fazy i kolejności zaplanowania, kontrolowane źródła losowości oraz jawne
   modelowanie opóźnień, zasobów i strat.
4. **Tempo wykonania i współbieżność aplikacji.** Oddzielić czas modelowanej
   sieci, czas obliczenia eksperymentu oraz tempo prezentacji. Wyjaśnić rolę
   pojedynczego właściciela stanu i osobnych zadań komunikacji lub zapisu.

Główna teza tego bloku: przejście na DES oddziela reguły czasowe modelowanej
sieci od harmonogramu wykonania programu. Obciążenie komputera i pauza GC
wydłużają obliczenie ustalonego eksperymentu, zamiast automatycznie stawać się
opóźnieniem pakietu lub przyczyną straty w modelu.

Istotne doprecyzowania:

- Gorutyny są mechanizmem wykonania, a DES sposobem modelowania. Mogą być
  używane w tej samej aplikacji; uzasadniamy zmianę konkretnej architektury.
- Sam DES ani stały seed nie gwarantują powtarzalności bez ustalonych
  wejść, źródeł losowości i kolejności zdarzeń jednoczesnych.
- DES umożliwia szybkie przechodzenie przez okresy bez zdarzeń. Szybkość
  obsługi zdarzeń i rozmiar dostępnego modelu nadal ogranicza sprzęt.

Planowana grafika: dwie osie czasu dla tego samego scenariusza, z przyjściami
co 10 ms czasu modelu i pauzą wykonania programu trwającą 100 ms. Pokazać
różnicę między rzeczywistymi wyzwoleniami w pierwotnej implementacji a
zachowaniem zaplanowanych czasów 10, 20, 30 ms w DES. Szczegóły pierwszej
osi muszą odpowiadać rzeczywistemu kodowi starej wersji.

Źródła do opracowania: historyczna implementacja przed migracją, sekcja 1.3
[planu architektury](architecture-plan.md),
[silnik zdarzeń](../simulator/engine/docs.md) i testy jego kolejności.

## Blok: model sieci i protokołu TCP

Osobny rozdział wyjaśniający, jak symulator odwzorowuje komunikację i gdzie
stosuje abstrakcje. Prowadzić opis wzdłuż drogi pakietu i powrotu ACK,
z diagramem pokazującym zasoby, kolejki i miejsca podejmowania decyzji.

**Aktualizacja autora z 2026-12-16 — zwięźlejsze istniejące 4.1–4.4.**
Po pięciu niezależnych przeglądach propozycji skrócenia autor zaakceptował
usunięcie powtórzeń przykładów liczbowych i ogólnych objaśnień podręcznikowych.
Zastąpić je krótkim opisem i odsyłaczami do konkretnych sekcji RFC lub
pierwotnych publikacji DRR/FQ. Zachować osiem figur, dwie tabele, warunki
przykładów oraz zasady, defaulty i granice naszej implementacji. Nie dodawać
teraz 4.5 ani zmieniać logiki symulatora. Wcześniejsze objętości i numery
stron poniżej są historią redakcji. Po skróceniu pięć nowych niezależnych
pełnych review wspólnej wersji całych 4.1–4.4, poprawki i kontrola składu;
AI i podobieństwa nadal dopiero po ukończeniu całego rozdziału 4.

Wdrożona redakcja V4: 4.1 ma 141 słów tekstu głównego, 4.2 — 430,
4.3 — 398, 4.4 — 250; razem 1219 zamiast 1990 (około 39% mniej),
z osobnym niezmienionym przypisem 29 słów. Osiem figur, dwie tabele
i ich podpisy zachowano. Treść rozdziału zajmuje strony 29–40 zamiast
29–41; usunięcie wynikającej ze składu pustej strony daje pełny PDF
58 zamiast 60 stron. Bez pomniejszania grafik lub czcionek i bez zmian
runtime. Zapis wersji i porównania:
`.repo-backups/thesis-reviews/2026-12-16-network-condensation/`.
Pięć nowych niezależnych pełnych review wspólnej V4: wszystkie bez wymaganych
poprawek. Końcowy PDF oraz zachowanie grafik, tabel i pozostałej treści
sprawdzone; raporty `implementation-review-1-v4.md` do
`implementation-review-5-v4.md` i końcowa weryfikacja w powyższym katalogu.
Bez nowych testów runtime, benchmarków, detektorów i commita.

**Uzgodniona podsekcja 4.1 — TCP Overview and Packet Journey.**
Około 300–400 słów: uporządkowany strumień bajtów, segmenty i ACK;
role nadawcy, forwardującego LB i odbiorcy; przykład SEQ=1 / 1000 B /
ACK=1001, następnie SEQ=1001 / ACK=2001; niepotwierdzone zakresy
i ograniczenia dalszego wysyłania; wpływ zasobów na powrót ACK.
Przykład dotyczy zestawionego połączenia NAT z natychmiastowymi ACK.
Trzy pionowe osie Client–Load balancer–Backend, czas w dół; brak skali
pomiarowej. Rozdzielenie wymian na rysunku służy czytelności, TCP może
mieć wiele segmentów bez potwierdzenia. Rozmiar 1000 B jest przykładowy.
Końcowy tekst ma około 340 słów (337 w zapisanej kontroli białych znaków);
tekst na stronie 29, figura 12 na stronie 30. Pięć niezależnych review tej
samej V2 potwierdziło treść i grafikę. Jedyna uwaga, wskazana dwukrotnie
jako P4: usunąć zdanie odsyłające do jeszcze nienapisanych podsekcji.
V3 usuwa to zdanie; obaj zgłaszający potwierdzili poprawkę i skład: PASS.
Końcowa wersja i materiały:
`.repo-backups/thesis-reviews/2026-12-15-tcp-overview/v3/`.
PDF skompilowany i sprawdzony wizualnie, 48 stron. Kontrole AI/podobieństwa dopiero
po całym rozdziale 4, wraz z podpisami. Nie wykonywać ich po samej 4.1.

**Uzgodniona podsekcja 4.2 — Links, Queues and Transmission Scheduling.**
Cel autora: 500–600 słów tekstu głównego, dwie tabele, intuicyjne FIFO,
DRR i WFQ oraz grafiki wspomagające wyjaśnienie. Końcowa V3 ma 574 słowa,
dwie tabele i dwie edytowalne ilustracje. Zakres: czas nadawania i propagacji,
pojemność oczekujących, współdzielony ingress, grant forwardingu,
fizyczne nadajniki profilu separate i domeny kolejkowania.
Tabela 1 porównuje zasoby obu profili; tabela 2 podaje kolejność pakietów
i bajty A/B dla tego samego backlogu. DRR wyjaśniono przez kwant 1500 B
i przenoszenie reszty, WFQ przez wirtualne etykiety zakończenia.
Figury 13–14 pokazują oś czasu łącza i zasoby LB. Przykład tabeli
potwierdzono istniejącymi testami; dziesięć celowanych testów sieci: PASS.
Pięć niezależnych pełnych review wspólnej V2: PASS, bez uwag. V3 jedynie
rozwija skrót NIC i skraca podpis tabeli 1, poprawiając podział akapitów.
Dwaj reviewerzy potwierdzili końcową redakcję, skład i tożsamość V3: PASS.
Końcowa wersja, strony 31–34, PDF 52 strony:
`.repo-backups/thesis-reviews/2026-12-15-links-queues/v3/`.
Detektory AI/podobieństwa dopiero po całym rozdziale 4.

Korekta autora z 2026-12-16: jawnie oddzielono polityki kolejki TX
(FIFO/DRR/WFQ) od algorytmu wybierającego backend. Jedno dodatkowe zdanie,
589 słów w aktualnej 4.2; tabele i grafiki bez zmian, PDF nadal 56 stron.
Wąska niezależna kontrola rozróżnienia względem kodu: PASS. Kompilacja bez
niezdefiniowanych odsyłaczy i przepełnień. Historia: `author-clarification-2026-12-16.md`
w tym samym katalogu; wcześniejsze V3 i pełne review pozostają zachowane.

**Rozwinięcie po review autora z 2026-12-16:** rozdzielono `Input`
(czekający FIFO), `Ingress` (wybór głowy kolejki) i `Link` (czas odbioru).
Nowa figura 14 definiuje modelowany NIC jako logiczne złożenie niezależnych
RX/TX jednego boku LB; sprzętu nie emulujemy w całości. Dopiero potem
wprowadzono `shared` i `separate`, krótko przed tabelą 1, ze składnią wyboru.
Tabela ma prostsze nazwy i wyjaśnienia. Figura porównawcza 15 pokazuje
teraz jawnie `Input FIFO` i `Ingress + Link` zamiast nieokreślonych RX.
Opis propagacji mówi wprost: `travel` to ustawialny delay sieciowy,
stały albo losowany z profilu przy każdej transmisji.
V3 do pięciu niezależnych pełnych review: 606 słów, dwie tabele,
trzy grafiki (13–15), strony 31–34, PDF nadal 56 stron. Materiały:
`.repo-backups/thesis-reviews/2026-12-16-nic-model/`.
Pięć niezależnych pełnych review tej samej V3: wszystkie PASS, bez uwag
wymagających korekty. V3 jest wspólną wersją pięciu ocen; źródła i PDF
odpowiadały zapisanym skrótom, skład sprawdzono w kolorze i szarości. Detektory nadal
odłożone do końca całego rozdziału 4.
Treść i grafiki 4.3 pozostają bez zmian, numery jej figur wynoszą teraz 16–17.

Dalsza korekta autora: V4 zmienia podpis pola `TXInterface` z „Timed NIC
serialization” na „Sending the packet”. Podpis figury wyjaśnia czas wysyłania
przez rozmiar pakietu i prędkość NIC. Wąskie ponowne review semantyki,
różnic i strony 32: PASS. Końcowa V4 nadal ma 606 słów tekstu głównego
i 56 stron PDF; grafiki i tekst poza wskazanym podpisem bez zmian.

**Uzgodniona podsekcja 4.3 — Connection Lifecycle and Flow Control.**
Handshake SYN/SYN+ACK/ACK; ręczny MSS bez negocjacji i PMTU;
okno odbiorcy rwnd oraz okno przeciążenia cwnd; opcjonalne Window Scaling;
sender SWS avoidance; FIN, RST i TIME_WAIT. Dwie wektorowe ilustracje:
przebieg zestawienia i zwykłego zamknięcia oraz przykład MSS 1000 B,
rwnd 6000 B, cwnd ograniczonego do 4000 B i 3000 B niepotwierdzonych.
Przykład izoluje rozliczanie kredytu od wzrostu cwnd po ACK.
Wyjaśnić przesuwany zakres odbiorczy i natychmiastowe konsumowanie danych
ciągłych; nie sugerować osobnej kolejki odczytu aplikacji.
Ręczny MSS ma domyślnie 1024 B; skalowanie jest domyślnie wyłączone,
receive capacity wynosi 65 535 B. SWS: pełny MSS, cała dostępna końcówka,
połowa największego okna lub override po 100 ms czasu wirtualnego.
Zero rwnd nadal blokuje nowe dane. MSL 30 s to założenie profilu,
więc 2MSL wynosi 60 s wirtualnych. Zakończenie payloadu i transportu
pozostają oddzielnymi momentami.
Wersja do pięciu niezależnych pełnych review: V3, 582 słowa tekstu,
strony 35–38, figury 15–16, PDF 56 stron. Materiały:
`.repo-backups/thesis-reviews/2026-12-15-tcp-flow/`.
Szesnaście istniejących celowanych testów TCP: PASS. Pięć niezależnych
pełnych review wspólnej V3 zakończone: cztery PASS bez uwag, jedno z P4
o możliwym utożsamieniu blokowania nowych danych z blokowaniem retransmisji.
V4 mówi jawnie, że dodatniego kredytu odbiorcy wymagają nowe dane;
autor uwagi ponownie sprawdził poprawkę, skład i tożsamość grafik: PASS.
Końcowy tekst ma 584 słowa, figury i strony pozostały bez zmian.
Na zakończenie tej podsekcji źródła i PDF odpowiadały manifestowi V4.
Późniejsze doprecyzowanie 4.2 zmienia cały PDF, zachowując tekst i grafiki 4.3.
Nie uruchamiać detektorów
AI/podobieństwa przed końcem całego rozdziału 4.

Korekta autorska MSS z 2026-12-16: V5 podsekcji 4.3 mówi „The simulator
uses a manually configured MSS and does not negotiate it during the TCP
handshake”, zamiast sugerującego różne profile „This profile”. Domyślne
1024 B, ustawienie przed handshake i brak PMTU discovery pozostają jawne.
Wąska niezależna kontrola z kodem: PASS. Końcowy tekst 591 słów, PDF 56 stron,
strona 35 sprawdzona wizualnie; zapis i skróty w `2026-12-15-tcp-flow/v5/`.

V6, dalsza redakcja autora: „Contiguous data is consumed immediately” oraz
„configured receive capacity limits the sliding range of accepted positions”
zastąpiono prostym opisem z przykładem ACK 1001/rwnd 2000 B i przesunięciem
zakresu 1001–3000 na 1501–3500 po odebraniu pierwszych 500 B.
Dane bez wcześniejszej luki są zwalniane od razu; dane poza luką czekają
na brakujące bajty. Wyjaśnienie dotyczy stanu odbiorcy i nie obiecuje
natychmiastowego wysłania ACK. Wąskie sprawdzenie z buffer.go i ack.go: PASS.
636 słów tekstu, PDF nadal 56 stron; strony 35–36 sprawdzone wizualnie.
Zapis źródeł i PDF: `2026-12-15-tcp-flow/v6/`. Bez detektorów przed końcem rozdziału.

V7, dalsza redakcja autora: zamiast ogólnego „credit” stosować konkretne
„1000 B left in cwnd”, „space left in rwnd” itp. Wprowadzono to we wszystkich
odpowiednich fragmentach i etykietach pracy; DRR zachowuje osobną porcję
bajtów „allowance”. Zasadę zapisano w thesis-style.md dla dalszego pisania.
Przykład figury 17: początkowo 3000 B w locie; wysyłamy 1000 B; kumulacyjny
ACK potwierdza wcześniejsze 3000 B; zostaje 1000 B w locie i 3000 B miejsca
w cwnd. Ilość potwierdzonych bajtów nie jest literalnym numerem ACK.
Wąskie sprawdzenie semantyki i rysunku: PASS. PDF 56 stron, 4.3 ma 668 słów,
4.2 ma 610 słów. Źródła i skróty: `2026-12-15-tcp-flow/v7/` oraz
`2026-12-16-nic-model/v5/`. Detektory nadal odłożone do końca rozdziału 4.

**Uzgodniona podsekcja 4.4 — Receiving Data and Generating ACKs.**
Cel autora: około 400 słów. Opisać metadane zakresów odbioru, scalanie
nakładających się zakresów i ACK wskazujący następny potrzebny bajt.
Domyślnie ACK jest natychmiastowy; opcjonalny delayed ACK potwierdza
parę segmentów lub czeka do limitu timera. Wyjaśnić pilne odpowiedzi
przy luce/duplikacie oraz koszt czekania przy oknie jednego MSS.
Dwa przykłady wektorowe: SEQ 1/2001/1001 → ACK 1001/1001/3001 oraz
przyjścia w 10/18 ms z timerem 40 ms i alternatywną odpowiedzią w 50 ms.
Rysunki dotyczą obsługi odbiorcy i emisji ACK, nie pomiarów ani chwili
odebrania ACK przez nadawcę. Pełne SACK i recovery pozostają do dalszych
podsekcji. Pięć niezależnych pełnych review tej samej wersji; AI i kontrole
podobieństwa dopiero po całym rozdziale 4. Bez zmian runtime i commita.

Uwaga do osobnej korekty kodu, odkryta przy weryfikacji źródeł 4.4:
`DelayedACKConfig.Valid()` dopuszcza dokładnie 500 ms (z odwołaniem do
RFC 5681), natomiast RFC 9293 §3.8.6.3 wymaga opóźnienia mniejszego
niż 0,5 s. Domyślne 40 ms i przykłady 4.4 są poniżej tej granicy.
Nie poprawiać zachowania protokołu przy okazji redakcji pracy; rozstrzygnąć
granicę walidacji osobno i uwzględnić ją, opisując dopuszczalne ustawienia.
Dowody i testy: `.repo-backups/thesis-reviews/2026-12-16-tcp-ack/`.

Pierwsza wersja podsekcji 4.4 (V2) jest napisana: 383 słowa prozy na stronie 39, figury 18–19
na stronach 40–41; cały PDF ma 60 stron. Trzynaście istniejących testów
zakresów, ACK i integracji z nadawcą/CPU: PASS. Pięć niezależnych pełnych
review tej samej V1: bez wymaganych poprawek. W V2 uwzględniono opcjonalne
doprecyzowania pełnego segmentu zajmującego całe okno jednego MSS oraz
usunięcie słowa „Full” przy ilustracyjnych segmentach 1000 B. Metadane
bufora i chwila emisji ACK są odróżnione od dostarczenia payloadu aplikacji
i odebrania ACK przez nadawcę. Końcowy wąski przegląd V2: PASS, bez nowych
uwag merytorycznych i problemów składu. Zapis wersji, PDF i źródeł: katalog
review powyżej; bez benchmarków, zmian runtime, detektorów i commita.

Korekta autora V5: zwykły pakiet ACK-only nie potwierdza kolejnego ACK;
konfigurowalne 40 ms nie jest wymaganiem RFC, a przypis podaje konkretną
referencję minimum timera w Linux 6.12 przy HZ=1000. ECN przedstawiono
jako abstrakcyjny sygnał warstwy IP: oznaczenie w kolejce → informacja
w TCP ACK, bez budowania pełnego IP. „Qualifying arrivals” zastąpiono
konkretnymi warunkami przyjścia DATA i startem nazwanego timera ACK.
Pierwsze DATA w 10 ms daje deadline 50 ms; drugie w 18 ms wywołuje ACK
wcześniej i anuluje timer, zamiast przesuwać termin na 58 ms.
407 słów tekstu głównego i 29 przypisu. Proza 39–40, figury 18–19 na 40–41,
PDF 61 stron. Wspólna V5 i raporty pięciu niezależnych review poprawek:
`.repo-backups/thesis-reviews/2026-12-16-tcp-ack/`. Bez zmiany logiki,
nowych testów/pomiarów, detektorów i commita.
Pięć niezależnych pełnych review poprawek wspólnej V5: PASS, bez wymaganych
zmian. Końcowy skład i skróty źródeł/PDF zweryfikowane; wersja nie zmieniła
się po review.

**Zmiana układu po uwadze autora — osobna podsekcja
„Lower-Layer Abstractions and Congestion Signaling”.**
Wyjaśnienie abstrakcji IP/ECN usunąć z 4.4. Pozostawić tam tylko wpływ
świeżego sygnału ECN na moment wysłania ACK. Pełne omówienie umieścić
w osobnej podsekcji rozdziału 4, po mechanizmach TCP, przed odniesieniem
do ns-3 i granicami porównania. Zachować obecne numery napisanych podsekcji.

Zakres nowej podsekcji:

1. Dlaczego model TCP potrzebuje skutków działania niższych warstw,
   mimo że symulator nie odtwarza całego stosu fizycznego, MAC i IP.
2. Zwięzła mapa „zjawisko sieciowe → reprezentacja w modelu → pominięte
   szczegóły”: pasmo i czas nadawania, propagacja, skończone kolejki,
   straty, duplikowanie i zmienne warunki. Odwołać się do zasobów z 4.2,
   bez ponownego opisywania FIFO/DRR/WFQ i wzoru czasu nadawania.
3. Przeciążenie kolejki sieciowej: odrzucenie pakietu albo wcześniejszy sygnał.
   Rozdzielić wybór pakietu do nadania od reguły oznaczania/odrzucania;
   omówić pojemność, próg zajętości i próg czasu oczekiwania.
4. ECN na konkretnym przebiegu: oznaczenie CE przypisane do IP → flaga ECE
   w TCP ACK → reakcja nadawcy/CWR. Wyraźnie oddzielić sygnał niższej
   warstwy od odpowiedzi TCP. Użyć ilustracji i krótkiego przykładu
   z oznaczeniem oraz bez niego; pełna kolejka nadal może odrzucać pakiety.
5. Granice abstrakcji i znaczenie dla eksperymentu: brak pełnej obsługi
   Ethernet/ARP, routingu IP i modelu fizycznego. Uwzględnić wpływ
   uproszczeń, odsyłając do opisanych profili forwardingowych zamiast
   powtarzać architekturę NAT/DSR/tunnel.

Przy pisaniu oprzeć opis o rzeczywisty kod i odpowiednie RFC; dla ECN
przywrócić cytowanie RFC 3168 w tej podsekcji, nie przy samej reakcji
timera ACK w 4.4. To rozwinięcie dotychczasowych roboczych punktów 1 i 6,
a nie dwa dodatkowe powtarzające się opisy tych samych abstrakcji.

Bieżąca redakcja V6 podsekcji 4.4 usuwa tylko rozwinięcie abstrakcji ECN
i nieużywaną teraz pozycję RFC 3168. Ma 377 słów prozy i 29 przypisu;
PDF 60 stron, strony 4.4 nadal 39–41, figury i ich numeracja bez zmian.
Wąska niezależna kontrola przeniesienia zakresu i składu: PASS,
`scope-move-review-v6.md`. Źródła/PDF zgodne z manifestem V6.

Autorska korekta wizualna V7 figury 19: większe puste przerwy (a)/(b)/(c),
pełne etykiety pierwszego/drugiego segmentu DATA z osobnym SEQ, rozsunięcie
napisów przy 10/18 ms, równe odstępy torów i strzałki, wyrównane paski
oczekiwania i szary anulowany odcinek 18–50 ms. Bez zmiany naukowej treści,
wartości, skali, tekstu pracy i podpisu. Figura nadal na stronie 41,
PDF 60 stron. Dwie niezależne wąskie kontrole wspólnej V7: wizualna
i zachowania wartości — obie PASS; nie jest to nowa runda pięciu pełnych
review podsekcji. Zapis: `2026-12-16-tcp-ack/figure19-design/` i `v7/`.

**Zatwierdzony dalszy układ rozdziału 4 — 2026-12-16:**

- **4.5 — RTT Estimation and Retransmission Timers.** Około 250–300 słów,
  RTT a RTO, estymacja i bezpieczna próbka, zwykła obsługa timera DATA,
  stały/adaptacyjny tryb i backoff, defaulty oraz nasze różnice względem
  RFC 6298. Jedna ilustracyjna oś czasu straty, retransmisji i ACK.
- **4.6 — Loss Detection and Recovery.** Fast retransmit i recovery,
  SACK przy kilku brakach oraz opcjonalne PRR. Jeden wspólny przykład;
  bez ponownego opisywania kumulacyjnego ACK z 4.4.
- **4.7 — Congestion Control Policies.** Zwarta tabela Tahoe, Reno,
  NewReno, CUBIC, BBRv1 i none, rola interfejsu polityk, istotne
  zachowania i ograniczenia kombinacji; szczegóły przez źródła.
- **4.8 — Lower-Layer Abstractions and Congestion Signaling.**
  Uzgodniony wyżej zakres abstrakcji, przeciążenia i CE/ECE/CWR.
  Odwołanie do zasobów z 4.2 zamiast ich ponownego wyjaśniania.
- **4.9 — Health Checks as Network Traffic.** Wspólna sieć i CPU,
  interwał, timeout, progi oraz spóźnione odpowiedzi. Decyzje o gotowości
  i wykorzystanie obserwacji pozostają w Architecture i rozdziale LB.
- **4.10 — Model Boundaries and ns-3 Reference.** Krótka mapa modelu,
  uproszczeń i zakresu dopasowanej referencji. Pełne wyniki i interpretacja
  porównań należą do rozdziału Testing and Evaluation.

Każda podsekcja ma wyjaśniać naszą realizację i jej konsekwencje. Ogólną
teorię streścić z precyzyjnym odsyłaczem do oryginalnego źródła. Nie dodawać
powtórnych wykładów TCP ani prezentować przykładów jako wyników pomiaru.

Podsekcja 4.5 jest napisana: końcowa V3 ma 280 słów tekstu głównego,
jeden wzór i wektorową figurę 20. Tekst na stronie 41, grafika z podpisem
na stronie 42; cały PDF 61 stron. Wcześniejsze 4.1–4.4 zachowano bez zmian.
Wskazano minimum 200 ms i reset backoffu po postępie DATA ACK jako decyzje
modelu, oddzielone od estymacji i zaleceń RFC 6298. Grafika przedstawia
założony przebieg 0/200/260 ms, z anulowanym terminem 600 ms, bez deklaracji
pomiaru. Zapis wersji i źródeł:
`.repo-backups/thesis-reviews/2026-12-16-tcp-rto/`.
Pięć niezależnych pełnych review wspólnej V2 wskazało jedną drobną korektę
lokalizatora RFC i opcjonalne doprecyzowanie dupACK. Uwzględniono oba w V3.
Dwie wąskie niezależne kontrole końcowych poprawek i PDF: PASS.
Raporty `review-1-v2.md` do `review-5-v2.md` oraz
`final-recheck-1-v3.md` i `final-recheck-4-v3.md`. Bez zmian runtime,
testów/benchmarków symulatora, detektorów i commita.
Korekta autora V4 dopowiada przyczynę reguły Karna: ACK potwierdza bajty,
lecz nie rozróżnia ich pierwszego wysłania od retransmisji, więc nie można
jednoznacznie ustalić początku pomiaru RTT. Samo potwierdzenie danych
pozostaje ważne. V4 ma 295 słów; układ stron 41–42, grafika, podpis
i reszta treści bez zmian. Zapis wersji w tym samym katalogu review.
Kolejna autorska decyzja V5 zmienia default minimum RTO na 1 s zgodnie
z natywnym ns-3 i RFC 6298. Zmieniono default Go, frontend i bieżące
presety, zachowując jawne mniejsze ustawienia oraz historyczne pomiary
200 ms. Tekst 4.5 ma teraz 300 słów, a figura 20 przedstawia momenty
0/1000/1060 ms i anulowany termin 3000 ms. Minimalne testy RTO oraz
zgodności presetów przeszły; review kodu, poprawki i quality review
zapisano w `.repo-backups/thesis-reviews/2026-12-16-rto-default-alignment/`.

**Wykonanie zaakceptowanego planu 4.6 — 2026-12-16:** około 300 słów,
krótki opis dowodów straty i fast retransmit, klasyczne recovery/partial ACK,
SACK jako informacja o zakresach oraz PRR jako limit bajtów do wysłania.
Zachować rozdzielenie polityki congestion control, wyboru braków i budżetu
recovery. Jeden wspólny przykład: osiem segmentów po 1000 B, braki 2 i 4,
ACK 1001 oraz SACK [2001,3001), [4001,8001). Ilustracja nie obiecuje
równoczesnych retransmisji ani tempa niezależnego od okien/pacingu/PRR.
Bez powtarzania 4.4 i 4.5. Pięć niezależnych pełnych review wspólnej
zamrożonej wersji, poprawki, kontrola PDF; AI dopiero po całym rozdziale 4.
Szkic V2 ma 274 słowa i figurę 21, strony 43–44; cały PDF 63 strony.
Materiały: `.repo-backups/thesis-reviews/2026-12-16-tcp-recovery/`.
Pięć niezależnych pełnych review wspólnej V2: wszystkie bez wymaganych
poprawek. Opcjonalne doprecyzowania MSS i lokalizatora NewReno zanotowano;
autor zlecił następnie osobnemu agentowi UI propozycję przeorganizowania
figury 21 według zasad czytelności wcześniejszych ilustracji.
Propozycja `ui-design-proposal.md`: trzy pasy Receiver → Feedback → Sender,
jeden rząd DATA oraz dwie kolumny rozdzielające przechowywanie payloadu
od kandydatów naprawy i warunku wysyłania. Zatwierdzony projekt wdrożono
w V4, dodając jawne MSS = 1000 B i przenosząc dłuższe objaśnienia do podpisu.
Zachowano wszystkie liczby i znaczenie przykładu; tekst główny 4.6 pozostaje
bez zmian (274 słowa). Dwie niezależne wąskie kontrole V4 — wizualna
w kolorze i szarości oraz merytoryczna porównawcza — zakończone PASS.
Figura 21 nadal zajmuje stronę 44, pełny PDF ma 63 strony. Raporty tej
iteracji są w `figure21-design/` powyższego archiwum. Bez detektorów AI,
zmian logiki symulatora i commita.
Korekta V5 zwiększa oba odstępy między panelami (a), (b) i (c) o 7 mm
przed osadzeniem. Strzałki przedłużono, bez zmiany treści i podpisu.
Figura pozostaje na stronie 44; pełny PDF nadal ma 63 strony.
Korekta V6 usuwa oznaczenie (c), łącząc raporty i reakcję nadawcy pod
wspólnym nagłówkiem (b) „Feedback and sender response”. Treść i odstępy
bez zmian; kontrola źródła i finalnego PDF bez uwag.
Korekta V7 zastępuje „Our PRR profile” określeniem „Our implementation
of PRR” i dodaje krótkie uzasadnienie PRR: płynne dopasowanie danych
w locie do zmniejszonego celu i ograniczenie nagłych serii wysyłania podczas
recovery. Odsyłacz obejmuje RFC 9937 §6–7. Tekst główny ma 305 słów,
PDF nadal 63 strony, podsekcja nadal zajmuje strony 43–44; grafiki bez zmian.

Podsekcja 4.7 „Congestion Control Policies” jest napisana: 251 słów tekstu
głównego i 48 słów w tabeli, łącznie 299 (bez podpisu, nagłówka i cytowań).
Sześć wariantów, Reno domyślnie, wspólne reguły wzrostu oraz krótkie
wyjaśnienia CUBIC i BBRv1 z ograniczeniami implementacji. Podsekcja i tabela 3
zajmują stronę 45; cały PDF ma 65 stron. Pięć niezależnych pełnych review
wspólnej V2: cztery PASS oraz jedna uwaga P3 o brakującym wskazaniu czasu
jako argumentu krzywej CUBIC. Doprecyzowanie „elapsed active time” uwzględniono
w V3; w V4 krótszy podpis przywraca całość na jedną stronę bez usuwania tekstu.
Materiały: `.repo-backups/thesis-reviews/2026-12-16-congestion-policies/`.
Końcowa wąska kontrola V4 potwierdziła poprawkę i kompletny skład na stronie 45:
PASS. Skróty źródeł i PDF zgodne; weryfikacja obejmuje też 44 pliki figur.
Wcześniejsze podsekcje i wszystkie figury zachowano. Bez zmian runtime,
detektorów AI/podobieństwa i commita. Kolejna podsekcja: 4.8 według zakresu powyżej.

Podsekcja 4.8 „Lower-Layer Abstractions and Congestion Signaling” jest napisana:
296 słów tekstu głównego na stronie 46 i figura 22 z podpisem na stronie 47.
Cały PDF ma 68 stron. Zwięzła mapa abstrakcji, rozdzielenie wyboru pakietu
od oznaczania/odrzucania, próg zajętości i czasu oczekiwania, klasyczne ECN,
CE/ECE/CWR, opcjonalność i granice modelu. Rysunek jest ilustracyjnym
porównaniem przyjęcia z CE i odrzucenia Not-ECT, bez deklaracji pomiaru.
Osiem istniejących celowanych testów potwierdziło mechanizmy; kod modelu bez zmian.
Pięć niezależnych pełnych review wspólnej V1: wszystkie PASS, bez wymaganych
poprawek. Końcowa V2 zawęża język i stopkę do precyzyjnego znaczenia oraz
rozszerza lokalizator RFC 3168 do §6.1.1–6.1.2. Wąski recheck V2 i obu stron,
także w szarości: PASS. Wcześniejsza proza i 44 poprzednie pliki figur zachowane.
Materiały: `.repo-backups/thesis-reviews/2026-12-16-lower-layer-ecn/`.
Bez benchmarków, detektorów AI/podobieństwa i commita. Kolejna podsekcja: 4.9.
Autorska korekta V3 z 2026-12-17 zastępuje nagłówek „Not-ECT DATA”
czytelniejszym „Non-ECN-capable DATA”. Zmieniono tylko tę etykietę figury 22;
tekst i podpis bez zmian, figura nadal na stronie 47.

Robocze podpunkty (mapa tematów, nie dodatkowe podsekcje):

1. **Zakres modelu sieci i abstrakcje niższych warstw.** Transport TCP
   odwzorowujemy jawnie, a działanie łączy opisujemy przepustowością, czasem
   nadawania zależnym od rozmiaru pakietu, propagacją, kolejkami i stratami.
   Uwzględnić zmienne warunki transmisji, duplikowanie i sygnalizację ECN.
   Wyjaśnić przyjęte uproszczenia oraz ich znaczenie dla eksperymentu.

   **Umowne adresowanie — ustalenie 2026-12-13.** Wyraźnie zaznaczyć,
   że VIP `198.18.0.1` jest przyjętym identyfikatorem w modelu. Zastąpił
   symboliczne `lb.local` przy zamianie adresów na reprezentację IPv4.
   Adres występuje w kluczu połączenia, hashach i metadanych forwardingu;
   nie jest rzeczywiście skonfigurowanym interfejsem VIP. Drogę pakietu
   wyznaczają połączenia obiektów symulacji i wybór backendu, bez ARP
   ani wyszukiwania trasy IP. Nie sugerować, że konkretna wartość adresu
   jest istotą modelu; może jednak wpływać na wynik algorytmów hashujących.

   **Zakres DSR i IPIP — ustalenie 2026-12-13.** Wyjaśnić dokładniej,
   że są to abstrakcyjne profile drogi żądania i odpowiedzi oraz kosztów
   zasobów. Przyjęta topologia nie odtwarza sieci przełączników i routerów,
   więc nie wykonujemy zmiany MAC, obsługi ARP, wyszukiwania tras IP ani
   pełnej enkapsulacji sieciowej. Gotowość backendu do obsługi VIP jest
   założeniem modelu. DSR pomija zasoby LB na powrocie, a IPIP dodatkowo
   nalicza 20 B nagłówka na odcinku LB–backend i udostępnia metadane tunelu.
   Nie pisać jednak, że niższe warstwy są całkiem pomijane: ich skutki
   odwzorowują łącza, kolejki, opóźnienia, straty i sygnalizacja przeciążenia.

2. **Implementacja TCP.** Stan połączenia, handshake i zamykanie, bajtowe
   SEQ/ACK, kumulacyjne potwierdzenia, MSS, okna nadawcze i odbiorcze oraz
   Window Scaling. Następnie RTT/RTO, retransmisje, fast retransmit/recovery,
   SACK, delayed ACK i ECN. Opisywać wybrany profil i jego ograniczenia,
   odwołując się do odpowiednich RFC i przykładów działania.
3. **Algorytmy kontroli przeciążenia.** Tahoe, Reno, NewReno, CUBIC i BBRv1.
   Pokazać wspólny cel oraz różnice reakcji na ACK, stratę i zmianę warunków.
   Tryb `none` opisać jako wariant odniesienia ograniczony przez `rwnd`.
   Oddzielnie wyjaśnić wybór recovery classic/PRR i zgodność opcjonalnych
   mechanizmów z poszczególnymi algorytmami. Zaznaczyć przyjęty profil BBRv1.
4. **Ingress: agregacja ruchu na wejściu.** Wyjaśnić bufory wejściowe FIFO
   i współdzielony odbiornik, do którego docierają pakiety z wielu źródeł.
   Pokazać, jak ta abstrakcja zastępuje szczegółowe odtwarzanie infrastruktury
   agregującej ruch przed LB. Uwzględnić istniejący wariant osobnych zasobów
   interfejsów po stronie klientów i backendów.
5. **Egress: wybór pakietu i nadawanie na łącze.** Opisać FIFO, DRR i WFQ,
   kolejki przepływów, dostępność wyjść i wspólny budżet forwardingu.
   Oddzielić wybór następnego pakietu od czasu jego nadania, który wynika
   z przepustowości i rozmiaru. Wyjaśnić rolę fizycznych serializerów w modelu
   oraz wariantu oddzielnych interfejsów TX.
6. **Abstrakcje niższych warstw i sygnalizacja przeciążenia.** Osobna
   podsekcja według zakresu „Lower-Layer Abstractions and Congestion
   Signaling” powyżej, zbierająca modelowane skutki sieciowe i pełne
   wyjaśnienie ECN. W podsekcjach TCP pozostawić tylko potrzebny wpływ
   tych sygnałów na ACK i reakcję nadawcy.
7. **Health checks jako ruch sieciowy.** Pokazać drogę sondy LB → backend → LB
   przez te same zasoby sieciowe i CPU co zwykły ruch. Wyjaśnić globalne
   ustawienia interwału, timeoutu i progów kolejnych porażek/sukcesów oraz
   wpływ kolejek, opóźnień i strat na ocenę zdrowia. Sonda jest abstrakcyjnym
   żądaniem i odpowiedzią, bez tworzenia połączenia TCP. Timeout kończy próbę
   po stronie LB; nie usuwa już podróżujących pakietów, a spóźniona odpowiedź
   nie zmienia zamkniętego wyniku. Sposób wykorzystania obserwowanego zdrowia
   opisać w osobnej sekcji modelu gotowości backendów.
8. **Odniesienie do ns-3 i granice abstrakcji.** Zestawić odpowiadające sobie
   elementy ścieżki pakietu i zaznaczyć różnice modeli. Obecne porównania
   dotyczą transportu w prostej topologii; nie przypisywać im walidacji
   wszystkich profili interfejsów ani algorytmów kolejkowania.

Ważne rozróżnienia do zachowania w tekście:

- Ingress jest elementem modelu z rzeczywistymi w sensie symulacji zasobami
  i kolejkami. Poglądowe węzły agregujące na rysunku topologii nie dodają
  samodzielnie kolejnego hopu, bufora ani opóźnienia.
- Algorytm LB wybiera backend, polityka TX wybiera następny pakiet,
  a przepustowość określa tempo jego nadawania.
- DRR/WFQ porządkują obsługę uprawnionych do wysłania przepływów;
  nie obiecują jednakowej przepustowości całych połączeń TCP.
- Granice warstw pokazujemy przez rolę mechanizmu: oznaczenie CE należy
  do IP, natomiast ECE/CWR i reakcja kontroli przeciążenia do TCP.

Planowane grafiki: droga DATA i ACK przez zasoby wejścia/wyjścia LB;
przykład obsługi tej samej kolejki przez FIFO, DRR i WFQ; oś czasu
wybranego przypadku TCP oraz porównanie przebiegu `cwnd` dla algorytmów.
Uwzględnić oś czasu sondy z kolejką i przekroczonym terminem odpowiedzi.
Zakres każdej grafiki i wybór przykładów ustalimy przy pisaniu rozdziału.

Źródła do opracowania:
[sieć](../simulator/internal/network/docs.md),
[łącza i kolejki](../simulator/internal/network/links/docs.md),
[TCP](../simulator/internal/network/protocols/tcp/docs.md),
[polityki TX](../visualizer/docs/language/tx-scheduling.md),
[health checks](../visualizer/docs/language/backend-availability.md#health-check-settings).

## Blok: model zasobów hosta

Uzupełnić model sieci o jawny koszt przetwarzania pakietów przez LB i backendy.
Przeznaczyć na ten model osobną sekcję, z własnym uzasadnieniem i przykładem.

**Zatwierdzony układ z 2026-12-17:** pięć niezależnych planów wskazało dwie
podsekcje. Autor zaakceptował opracowanie całego rozdziału naraz. Cel:
około 650–750 słów z podpisem, 2–3 strony i jedna kompaktowa ilustracja.
Krótkie wprowadzenie odsyła do 2.2; nie tworzyć oddzielnej motywacji.

1. **5.1 — CPU Service and Admission.** Przyjęcie do obsługi, wspólne rdzenie
   i FIFO, odrzucenie przy braku miejsca, różnica między zadaniami aktywnymi
   i oczekującymi. Kolejność rozpoczynania nie gwarantuje kolejności zakończenia.
   Koszt na zadanie i pułap c/s dla stałego dodatniego czasu obsługi;
   odróżnić go od przepustowości transferu TCP.
2. **5.2 — Changing Available CPU Capacity.** Normalna i ograniczona dostępność,
   limit nowych rozpoczęć, zakończenie trwających zadań bez przerwania,
   zatrzymanie nowych startów przy zerze rdzeni i wznowienie zachowanej FIFO.
   Wykorzystać jeden wspólny przykład, bez osobnego katalogu metryk.

Jedna oś czasu: dwa rdzenie, dwa miejsca oczekiwania, obsługa 10 µs.
A przychodzi w 0 µs, B w 1, C w 2, D w 3. Dostępność spada do zera
na [5,15) µs. A/B kończą w 10/11, C/D startują w 15 i kończą w 25;
E przychodzi w 12 i jest odrzucony z pełnej FIFO. Założenie ilustracyjne,
nie wynik pomiaru. Oś podpisana „Virtual time (µs)”.

Bez powtórek: opcjonalność i rozmieszczenie CPU w 2.2, wątki/rdzenie w 2.3,
samplery w 2.5, DES w 3, sondy w 4.9, zakres ns-3 w 4.10. Metryki pozostają
w 9, język konfiguracji w 7, wyniki eksperymentów w 10. Szczegóły planów:
`.repo-backups/thesis-reviews/2026-12-17-host-chapter-plan/`.
Źródła: [CPU](../visualizer/docs/language/cpu.md),
[zewnętrzne obciążenie](../visualizer/docs/language/outside-cpu-work.md).

## Blok: load balancer i sterowanie wagami backendów

Wyjaśnić osobno wybór backendu dla nowego połączenia oraz zmianę warunków
tego wyboru przez control plane. Uzasadnić rozdzielenie tych odpowiedzialności.

1. **Rola balancera L4.** Powstanie i utrzymywanie mapowania połączenia,
   forwarding pakietów, timeouty, dostępność backendów oraz przyjęte tryby
   ścieżki ruchu. Istniejące mapowanie zachowuje backend po zmianie algorytmu
   lub wag; awaria nie przenosi automatycznie aktywnego strumienia TCP.
2. **Dostępne algorytmy.** RR, WRR, Random, LC, WLC, P2C, Source Hashing,
   Flow Hashing, Consistent Hashing, Maglev, SED i NQ. Pogrupować je według
   potrzebnych danych i sposobu wyboru. Dla każdej rodziny podać prosty
   przykład na małej topologii. Rozróżnić liczbę mapowań, liczbę przydziałów,
   przesłane bajty i rzeczywiste obciążenie zasobów.
3. **Wagi bazowe.** `base-weights manual` i `auto`: wartości zadane przez
   użytkownika albo wyliczane z zasobów. Wyjaśnić wzór oraz jego założenia.
   Automatyczna inicjalizacja wag sama nie uruchamia adaptacyjnego sterowania.
   WRR, WLC, SED i NQ korzystają z wielkości dodatnich wag; pozostałe algorytmy
   używają ich do wykluczenia backendu o wadze zerowej.
4. **Dane dostępne kontrolerowi.** Wyniki sond zdrowia i ich opóźnienia oraz
   raporty zasobów wymagane przez wybraną politykę. Odwołać się do mechaniki
   health checks opisanej w części o sieci. Tutaj wyjaśnić wykorzystanie
   dostarczonych obserwacji i ich starzenie; brak raportu odróżnić od pomiaru
   zerowego obciążenia.
5. **Polityki control plane.** `static`, `latency-threshold`, `load-threshold`,
   `latency-feedback` i `load-feedback`. Na przykładzie wyjaśnić różnicę między
   przekroczeniem progu a stopniową korektą. Opisać harmonogram decyzji,
   domyślny zegar wirtualny oraz modelowany koszt pracy kontrolera.
   **Zegar `real` — ustalenie autora z 2026-12-14:** wyraźnie oznaczyć jako
   mocno eksperymentalny i niezalecany do właściwych eksperymentów,
   porównywania algorytmów i pomiarów wymagających powtarzalności.
   Harmonogram decyzji zależy wtedy od czasu rzeczywistego, a nie od osi
   czasu symulacji. Wydajność maszyny, tempo wykonania i narzut obserwacji
   mogą zmienić wirtualne momenty decyzji oraz dalszy przebieg modelu;
   sam seed tego nie kontroluje. Do takich badań stosować `virtual`.
   Rozdzielić zegar wyzwalania od wykonania decyzji: także w trybie `real`
   kontroler działa na właścicielu modelu i korzysta z jego zasobów;
   od osi czasu symulacji odłączony jest zewnętrzny bodziec czasowy.
6. **Przebieg aktualizacji wag.** Dostarczona obserwacja → decyzja polityki →
   propozycja → uwzględnienie zdrowia i drain → waga używana przez LB.
   Wyjaśnić trzy wartości: bazową, proponowaną i zastosowaną, np.
   `1 → 0,4 → 0`, gdy backend jest wyłączony z nowych przydziałów.
   Wagi należą do LB, więc ich zastosowanie nie wymaga wysyłania polecenia
   do backendu. Omówić pierwszeństwo zmian scenariusza i kolejnych decyzji.

Planowane grafiki: niewielka topologia z kolejnymi przydziałami oraz pętla
backend → dostarczona obserwacja → kontroler → wagi LB → nowe połączenia.
Przebieg wag w czasie pokazać przy wynikach eksperymentu.

Źródła do opracowania: [balancer](../simulator/nodes/balancer/docs.md),
[algorytmy](../visualizer/docs/language/algorithms.md),
[control plane](../visualizer/docs/language/control-plane.md).

## Blok: przeciążenia, ruch SYN-only i ochrona backendów

Zwięzła część łącząca skończone zasoby z zaimplementowanymi mechanizmami
ochronnymi. Może być podrozdziałem modelu endpointów i ich dostępności.

1. **Ruch atakujący i zwykły.** Grupy `syn-only` generują SYN bez dokończenia
   handshake. Pokazać burst takich źródeł równocześnie ze zwykłymi klientami
   oraz wpływ na zasoby i powodzenie zwykłych transferów.
2. **Mechanizmy backendu.** Rate limiting globalny i per IP, pojemność
   oczekujących handshake oraz SYN cookies przy przepełnieniu. Wyjaśnić,
   który zasób chroni każdy mechanizm, gdzie działa i jak jest konfigurowany.
3. **Ocena ochrony.** Ten sam scenariusz z ochroną i bez: przyjęte/odrzucone
   pakiety, zajęty backlog i udane zwykłe połączenia. Określić zakres modelu;
   nie utożsamiać tego testu z walidacją odporności produkcyjnego stosu TCP.

Źródła: [źródła SYN-only](../docs/syn-only-sources.md),
[rate limiting](../docs/rate-limits.md),
[limity handshake](../docs/handshake-limits.md),
[SYN cookies](../docs/syn-cookies.md).

## Blok: język scenariuszy i transpilator

Osobna, istotna część realizacji inżynierskiej. Zaczynać od krótkiego programu
i pokazać, jak powstaje z niego konfiguracja przyjmowana przez symulator.

1. **Cel języka.** Zwięzły opis eksperymentu, czytelne jednostki, grupy
   endpointów, profile losowości i zmiany w czasie. Na jednym przykładzie
   porównać źródło `.lb` z odpowiednim fragmentem rozbudowanego JSON.
2. **Składnia i znaczenie.** Deklaracje `run`, `defaults`, `tcp`, balancer,
   backendy, klienci i bloki `at`. Pokazać wartości domyślne, identyfikatory,
   jednostki oraz reguły poprawności, np. rosnący czas kolejnych bloków `at`.
3. **Analiza leksykalna i parser.** Tokeny, ich położenie w źródle oraz
   własny parser rekurencyjny budujący drzewo składniowe. Wyjaśnić, dlaczego
   takie rozwiązanie pasuje do przyjętej gramatyki i diagnostyki edytora.
   Nie przypisywać tej decyzji nieprzeprowadzonych porównań narzędzi.
4. **Budowanie konfiguracji docelowej.** Rozwiązywanie nazw, sprawdzanie
   jednostek, uzupełnianie domyślnych wartości i rozwijanie grup. Zmiany `at`
   przekształcać do pełnych stanów konfiguracji. Wyjaśnić analizę znaczenia
   jako część tego procesu, zgodnie z rzeczywistym podziałem implementacji.
5. **Transpilator i diagnostyka.** Źródło → tokeny → drzewo → JSON v2 →
   walidacja lokalna → walidacja backendu. Kod TypeScript działa w przeglądarce;
   Go i CLI przyjmują gotowy JSON. Pokazać błąd z zaznaczeniem miejsca
   w edytorze oraz zgodność konfiguracji wygenerowanej z oczekiwanym JSON.

Planowana grafika: etapy transpilacji na jednym krótkim przykładzie.
Język opisać przez reprezentatywne konstrukcje; pełną listę właściwości
pozostawić w dokumentacji użytkowej.

Źródła do opracowania:
[transpilator](../visualizer/src/scenario-language/compile.ts),
[parser](../visualizer/src/scenario-language/parser.ts),
[przewodnik języka](../visualizer/docs/scenario-language.md).

## Blok: frontend, kontrakt scenariusza i komunikacja

Krótsza część opisująca obsługę eksperymentu i granicę frontend–backend.
Prowadzić opis od przygotowania scenariusza do obserwacji i zakończenia runu.

1. **Kontrakt scenariusza.** `fixed` oraz mapa pełnych `states` indeksowana
   czasem wirtualnym, począwszy od `0`. Pokazać, które ustawienia pozostają
   stałe, a jakie zasoby i obciążenie można zmieniać. Opisać oczekiwania wobec
   identyfikatorów, czasu w granicach runu oraz dozwolonych zmian endpointów.
2. **Walidacja i przygotowanie.** Sprawdzenia w przeglądarce i autorytatywna
   walidacja Go przed startem; wcześniejsze wyliczenie zmian i atomowe
   zastosowanie ich przez silnik w zadanej chwili. Oddzielić kolejność bloków
   źródła od kolejności kluczy obiektu JSON.
3. **Edycja i podgląd topologii.** CodeMirror, diagnostyka, presety i kompilacja.
   Planned topology pokazuje konfigurację dla wybranego czasu, a live topology
   prezentuje stan obserwowanego runu. Podgląd planu nie przewiduje rozkładu
   ruchu ani wyniku symulacji.
4. **HTTP i dwukierunkowy WebSocket.** Opisać faktyczny podział: HTTP służy
   m.in. walidacji, uruchomieniu, definicji topologii i odczytowi zapisanych
   wyników; WebSocket przesyła telemetrię, zakończenie, polecenie Stop oraz
   żądania i odpowiedzi szczegółów wskazanego obiektu. Nie utożsamiać wszystkich
   działań interfejsu z komunikacją przez WebSocket.
5. **Aktualizacje i cykl życia runu.** Agregaty zamiast pełnego stanu każdego
   klienta, szczegóły na żądanie, identyfikacja runu i rewizji topologii,
   numerowanie publikacji oraz pewne komunikaty końcowe. Oddzielić rzeczywisty
   interwał odświeżania UI od wirtualnego czasu symulacji i próbkowania wyników.

Planowane grafiki: ekran edycji i dwóch widoków topologii oraz krótki diagram
sekwencji: walidacja → Start HTTP → telemetria WS → Stop/zakończenie → Results.
Kontrakt scenariusza, format publikacji i konfigurację zbierania metryk
przedstawić jako osobne umowy o różnych rolach.

## Blok: metryki i trwały zapis rezultatów

Poniższy blok to wcześniejszy zakres tematyczny. Aktualny, skrócony podział
i granice migracji określa późniejszy plan „Rozdział 9 — plan wstępny
i migracja zapisu z architektury, 2026-12-19”.

Wyjaśnić powód zastosowania PostgreSQL oraz sposób oddzielenia zapisu od
wykonania modelu. To część architektury aplikacji, z własnymi ograniczeniami.

1. **Co zapisujemy.** Podsumowanie runu, wybrane przez użytkownika próbki
   metryk i pomiary transferów. Pokazać konfigurację selekcji pól, jednostki,
   interwał wirtualny oraz próbki początku i końca życia klienta.
   Telemetrię widoku na żywo odróżnić od historii przeznaczonej do bazy.
2. **Przepływ danych.** Odczyt stanu w bezpiecznej granicy wykonania →
   odłączona próbka → ograniczony bufor → gorutyna zapisująca partie →
   PostgreSQL. Osobna gorutyna nie odczytuje równolegle zmiennego świata.
   Nie czekamy na operację SQL w głównej ścieżce silnika; samo zebranie
   i zakodowanie próbki nadal ma koszt obliczeniowy.
3. **Dlaczego bufor i zapis partiami.** Rozdzielenie tempa symulacji od
   opóźnienia bazy i ograniczenie liczby operacji zapisu. Wyjaśnić budżet
   pamięci oraz progi wielkości, liczby rekordów i czasu rzeczywistego,
   po których worker zapisuje partię. Zakończenie modelu nie przerywa
   opróżniania bufora.
4. **Przeciążenie i błędy.** Rozrzedzanie próbkowania przy presji bufora,
   odrzucenie próbki bez oczekiwania przy braku miejsca oraz limit historii
   całego runu. Opisać retry z exponential backoff i jitterem, deduplikację
   rekordów oraz rozróżnienie wyniku symulacji i stanu utrwalenia danych.
   Pokazać konsekwencje niepełnej historii dla późniejszej interpretacji.
5. **Warstwa persystencji i Results.** Role tabel, identyfikacja runu,
   indeksy odpowiadające zapytaniom i uzasadnienie PostgreSQL. Podsumowania,
   dane doładowywane na żądanie, eksport i agregaty, w tym AVG oraz p95/p99,
   muszą mieć jasno określone źródło i znaczenie. p95/p99 dotyczą czasów faz
   transferu, nie ogólnej historii snapshotów. Zaznaczyć zachowanie przy braku wybranych
   pól i uciętej historii.

Planowane grafiki: producent → bufor → worker → baza, z oznaczeniem dwóch
zegarów, oraz niewielki diagram tabel. Uzasadnić wybór przez wymagania projektu:
ograniczoną pamięć, dalszą analizę wyników i izolację od opóźnień SQL.

Źródła do opracowania:
[zbieranie i buforowanie](../simulator/internal/results/recording/docs.md),
[PostgreSQL](../simulator/internal/results/storage/docs.md).

## Blok: testy i ocena działania na różnych obciążeniach

Umieścić po opisie realizacji. Pokazać poprawność mechanizmów oraz użyteczność
symulatora do porównywania algorytmów i polityk. Testy projektujemy przy pisaniu
tego rozdziału; samo zapisanie planu nie oznacza wykonania nowych pomiarów.

1. **Poprawność i regresje.** Najważniejsze invarianty, kolejność zdarzeń,
   przepływ DATA/ACK, transpilacja do oczekiwanego JSON oraz odseparowany zapis.
   Wybrać reprezentatywne testy, zamiast przepisywać katalog testów jednostkowych.
2. **Rodziny obciążeń pokazujące różnice algorytmów LB.** Jednorodne backendy;
   różne zasoby CPU i łączy; mieszane długości transferów; bursty i zmiany puli.
   Dla haszowania sprawdzić stabilność przydziałów nowych kluczy po zmianie puli.
   Nie wyciągać z tego wniosków o cache aplikacji, którego nie modelujemy.
3. **Porównanie control plane.** Statyczne wagi i polityki adaptacyjne dla
   tego samego ważonego algorytmu, np. WRR. Zmiana obciążenia lub zasobów →
   obserwacja → korekta wag → wpływ na nowe połączenia. Pokazać opóźnienie
   reakcji, stabilność wag i narzut sond oraz raportów.
4. **Warunki porównania.** W obrębie przypadku używać tego samego workloadu,
   zasobów, ustawień TCP i zadanych źródeł losowości. Dla losowych wariantów
   powtórzyć pomiary z wieloma seedami. Dobierać przypadki ujawniające różnice,
   a wnioski wiązać z ich warunkami; nie poszukiwać uniwersalnego zwycięzcy.
5. **Miary i interpretacja.** Przydziały i obciążenie backendów, udane oraz
   nieukończone transfery, goodput, czas transferu, dropy CPU/sieci i kolejki.
   W osobnej części podać koszt rzeczywistego wykonania i profilowanie.
   Porównania transportu z ns-3 przedstawić z dopasowaniem konfiguracji oraz
   wyjaśnieniem rozjazdów; ich zakres nie obejmuje automatycznie całego LB.

Planowane prezentacje: mała topologia i tabela z przydziałami, wybrane
przebiegi obciążenia/wag oraz zwarte porównania wyników. Rozdzielić wyniki
już zebrane i pomiary, które dopiero trzeba przeprowadzić do pracy.

## Blok: profilowanie i optymalizacja wydajności

**Obowiązkowa korekta po napisaniu rozdziału 11:** w podsekcji 3.4
(`sec:event-storage`, `papers/enginering-thesis/output/thesis.tex`) zamienić
„A detailed performance analysis of this design, including measurements,
is planned for Chapter~\ref{sec:profiling-and-optimization}” na odsyłacz
do gotowej treści, np. „A detailed performance analysis of this design,
including measurements, is presented in
Chapter~\ref{sec:profiling-and-optimization}”. Zrobić to po dodaniu
odpowiedniej analizy i pomiarów, przed końcową kompilacją rozdziału 11.

Osobna część po opisie realizacji i testów, przed dalszymi kierunkami rozwoju.
Prowadzić wywód przez problem → profil → zmianę architektury → sprawdzenie
zachowania → pomiar skutku. Wybrać kilka zmian o największym znaczeniu;
pełny rejestr decyzji pozostawić jako materiał źródłowy.

**Koszt samplerów — dopisek autora 2026-12-19.** Rozwinąć odsyłacz z 7.4:
przy rozpoczęciu pracy CPU przygotowane powiązanie wywołuje Sample(rng).
Normalny i t-Studenta używają w obecnej implementacji odwrotności dystrybuanty
na zachowanej masie prawdopodobieństwa, z numeryczną bisekcją jako fallbackiem.
Nie przypisywać ich kosztu losowaniu kolejnych punktów w prostokącie pod
wykresem. Przykład geometrycznego rejection sampling usunięto z 7.4 na
polecenie autora; nie przywracać go jako opisu naszej implementacji.
Odróżnić rzeczywistą ścieżkę także od odrzucania
nadmiaru przy dokładnym losowaniu liczb całkowitych w uniform/integer.go,
które usuwa błąd modulo. Profilować rzeczywistą ścieżkę: generator, obliczenia
kwantyla i ewentualne iteracje; oddzielić przygotowanie profilu od Sample.
Nie ogłaszać bottlenecku ani zysku bez pomiaru i nie wprowadzać optymalizacji
podczas pisania 7.4. Po ukończeniu analizy zamienić jej zapowiedź w 7.4
na odsyłacz do gotowych wyników.

### Skrócony plan rozdziału 11 — 2026-12-20

Na życzenie autora skupić rozdział na najważniejszych decyzjach i ich skutkach.
Cel: około 4–6 stron, pięć podsekcji. Konstrukcja silnika jest już opisana
w 3.4–3.5; tutaj odsyłać do niej i wyjaśniać koszt, zamiast powtarzać algorytmy,
diagram generacji lub pełną historię optymalizacji. Poniższe pięć podsekcji
zastępuje wcześniejszy szerszy podział na siedem części.

1. **11.1 Measurement Method and Baseline.** Krótko określić drogę DATA+ACK
   oraz dłuższy headless przebieg modelu z hostami. Wyjaśnić, co jest liczone
   jako pakiet, i oddzielić oba testy od pełnej aplikacji. Podać sprzęt, Go,
   wersje kodu, `GOMAXPROCS`, okna rozruchu i pracy po rozgrzaniu.
   Przepustowość mierzyć bez profilera; osobno zebrać profile `pprof` CPU
   i alokacji. Koszty flat i cumulative nie są niezależnymi składnikami sumy.
   Zachowanie potwierdzać invariantami pakietów, ACK, bajtów, strat i czasu
   wirtualnego przed/po każdej zmianie optymalizacyjnej.
2. **11.2 Reducing Allocations and Garbage Collection.** Główny problem:
   tworzone dla pakietów closures i przechwycony kontekst uciekający na stertę.
   Zastąpienie ich jawnym odbiornikiem oraz rodzajem operacji w dostarczaniu,
   zdarzeniach i pracy CPU. Handler jest zdefiniowany wcześniej; zdarzenie
   niesie dane operacji zamiast nowej funkcji z przechwyconymi zmiennymi.
   Dodać stabilne przechowywanie pakietu, przekazywanie wskaźnika i kopię przy
   modyfikacji. Zestawić profile CPU przed/po oraz spadek alokacji i pracy GC.
   Nie utożsamiać każdej closure z alokacją ani samej ucieczki z wyciekiem pamięci.
3. **11.3 Event Storage and Timer Management.** Sloty rekordów, kopiec indeksów,
   ponowne wykorzystanie miejsca i uchwyty slot+generacja eliminujące `byID`.
   Wspomnieć analogiczne sloty kontekstów dotarcia zamiast `arrivalEvents`.
   Pokazać sens zmiany RTO: przesunięcie terminu istniejącego zdarzenia
   i naprawa jego pozycji zamiast anulowania oraz tworzenia nowego rekordu.
   Zdarzenia wykonane i anulowane nadal są usuwane z kolejki; nie twierdzić,
   że nigdy nie usuwamy elementów kopca. Floyd dotyczy naprawy korzenia przy
   pobieraniu zdarzenia, nie inicjalizacji kopca. Odwołać do 3.4, bez ponownego
   wykładu kolejki priorytetowej. Nie przypisywać częściom łącznego pomiaru
   osobnych przyspieszeń, jeżeli nie były mierzone oddzielnie.
4. **11.4 Compact Data and Cheaper Lookups.** Najważniejsze przykłady:
   kolejność pól według wyrównania ograniczająca padding, zwarte typy
   i współdzielony niezmienny `ClientKey`. Na polecenie autora z 2026-12-20
   pominąć opcjonalne dane SACK jako osobny przykład optymalizacji;
   skoncentrować podsekcję na ważniejszych zmianach.
   Rozróżnić usunięcie mapy silnika od zachowanych map połączeń, dla których
   kanoniczny `*ClientKey` umożliwia szybszą ścieżkę dostępu w użytej wersji Go.
   Wyjaśnić, dlaczego identyczna wartość pod innym adresem nie wystarcza,
   i zachować uzgadnianie tożsamości klucza na granicach systemu.
   Podać 2–3 zmiany rozmiaru struktur; odróżnić rozmiar, klasę alokatora
   i całkowitą żywą pamięć. Nie obiecywać usunięcia całego paddingu.
5. **11.5 Results and Remaining Limits.** Jedna tabela przed/po:
   pakiety/s, alokacje i bajty na jednostkę pracy, cykle i pauzy GC;
   czas CPU GC/mark assist tylko z odpowiadającego profilu lub kolektora.
   Oddzielne wiersze dla pojedynczej wymiany DATA+ACK i dłuższego przebiegu.
   Krótko wspomnieć wrażliwość na `GOMAXPROCS`, koszt samplerów zapowiedziany
   w 7.4 oraz odrzuconą próbę `Packet32`. Wniosek praktyczny: więcej wariantów
   eksperymentu w tym samym czasie, bez zmniejszania szczegółowości modelu.
   Zaznaczyć, że główna kampania była sterowana `pprof`; szczegółowe badanie
   cykli, IPC, cache i branch prediction wymaga liczników sprzętowych.
   `pprof` mierzy próbkowany czas CPU, nie cykle. PDES i inne duże kierunki
   pozostawić w Future Work.

**Liczby i ich pochodzenie — ustalenie przed pisaniem.** Rejestr w
`architecture-plan.md` zachowuje historyczne porównanie początku kampanii
z wersją po `1c2c38e`, przy `GOMAXPROCS=32`: `289 016 → 1 714 119` pakietów/s
(około 5,93×), `42 → około 1` logicznych alokacji i `2248 → 48 B` na pakiet,
`142,81 → 28,80` cykli GC/s oraz `164,82 → 16,46 ms` pauz GC/s.
Osobny mikrobenchmark DATA+ACK daje `85 → 2` alokacje i `4544 → 96 B`.
Pomiary pochodzą z różnych dni, a wskazane stare surowe archiwum jest obecnie
niedostępne w workspace; nie przedstawiać ich jako nowej serii A/B.

Dostępny późniejszy raport `benchmarks/results/2026-12-07-tcp-regression/README.md`
po poprawkach TCP podaje około `1 537 240` pakietów/s przy P32 i `1 449 198`
przy P2, nadal około `48 B` i jednej alokacji na pakiet. Rozróżnić wynik dawnej
kampanii optymalizacyjnej od późniejszej wersji modelu. Deklarowane przez autora
około 2 mln pakietów/s i 2–3 tys. cykli/pakiet wymagają wskazania odpowiadającego
pomiaru. Nie przedstawiać zaokrąglenia ani oszacowania z częstotliwości jako
pomiaru sprzętowych cykli i nie uruchamiać teraz benchmarków w ramach planowania.

Porównanie z ns-3 ograniczyć do krótkiego kontekstu w 11.5, bez kolejnej
rozbudowanej sekcji lub obowiązkowego wykresu. Zachować warunki historycznego
wyniku z 2026-12-06: transfer 256 MiB, dwa łącza 100 Mbit/s, NewReno,
10 uruchomień na wariant; `195,4264 ms` wobec `1536,0594 ms`, czyli `7,86×`.
To pętla modelu na WSL2, bez modelowanego CPU hostów, UI i bazy; nasz commit
`8876f455d815`, pośrednik ns-3 jako router IPv4. Sprawdzić aktualność po
poprawkach TCP i adaptera. Nie utożsamiać tego wyniku ze wzrostem szybkości
własnego silnika ani z przewagą dla wszystkich workloadów load balancingu.

Warunek wspólny dla opisanych optymalizacji: zachowanie tej samej logiki
modelu, potwierdzone zgodnością pakietów, bajtów, strat, ACK, czasów wirtualnych
i pozostałych właściwych danemu przypadkowi invariantów. Nie łączyć poprawy
wydajności ze zmianą poziomu szczegółowości ani późniejszymi poprawkami TCP.
Podać również przykład próby bez oczekiwanego zysku, np. cofniętego `Packet32`.

Planowane ilustracje: para flamegraphów CPU przed/po z czytelnymi gałęziami
przepływu pakietu i GC oraz jedna zwarta tabela alokacji, czasu i GC.
Ewentualny mini przykład callback → odbiornik+rodzaj operacji tylko wtedy,
gdy ułatwi zrozumienie bez powielania grafiki z rozdziału 3. Nie dodawać
osobnej grafiki dla każdej optymalizacji.

**Ustalenie autora — Appendix B: Benchmark Results Before and After
Optimization (2026-12-20).** Pełne dostępne zestawienia benchmarków przed/po
umieścić w osobnym załączniku, analogicznie do tabel w Appendix A.
Preferowana forma: same tabele, bez interpretacji i bez powtarzania wywodu
z rozdziału 11. Zostawić jedynie krótkie podpisy oraz niezbędne metadane:
wariant optymalizacji, wersje kodu, workload, jednostkę pracy, środowisko,
`GOMAXPROCS`, rozruch/rozgrzane okno i liczbę powtórzeń. Rozdzielić wyniki
mikrobenchmarku DATA+ACK, dłuższego przebiegu modelu oraz profili CPU;
nie mieszać pracy z profilerem i bez profilera. Kolumny: miara, przed, po
i zmiana, jeżeli porównanie jest uzasadnione. Brak pomiaru oznaczyć jako
brak danych. Historyczne wyniki i ograniczoną dostępność ich źródeł opisać
krótką notą o pochodzeniu, bez dorabiania brakujących wartości.
W rozdziale 11 pozostawić tylko wybrane wyniki i odsyłacz do Appendix B.
Załącznik opracować podczas pisania rozdziału; samo to ustalenie nie wymaga
nowych benchmarków ani zmiany bieżącego PDF.

Udziały procentowe flamegraphu zestawiać z pracą wykonaną w oknie profilu:
większy procent po zmianie nie musi oznaczać większego kosztu na pakiet.
Pauzy GC nie opisują całego kosztu CPU GC. Zysków kolejnych etapów nie sumować.
Przy pisaniu dobrać porównywalne profile i zachować informacje o pochodzeniu
pomiarów historycznych oraz o późniejszych zmianach wersji modelu.

Źródła do opracowania:
[pełny rejestr decyzji optymalizacyjnych](architecture-plan.md#e9-pełny-rejestr-decyzji-optymalizacyjnych--stan-2026-12-02),
[historyczne porównanie początku i końca kampanii](architecture-plan.md#efekt-od-początku-kampanii-a-nie-suma-procentów-etapów),
[metodyka packet flow](../benchmarks/packet-flow/README.md),
[późniejszy pomiar po poprawkach TCP](../benchmarks/results/2026-12-07-tcp-regression/README.md),
[historyczny raport porównania z ns-3](../.repo-backups/ns3-comparison-2026-12-06/comparison.md).

Po napisaniu rozdziału: pięć niezależnych review zgodności tekstu z kodem
i danymi, poprawki i końcowy przegląd. Zaktualizować zapowiedzi w 3.4,
przypisach o `*ClientKey` i 7.4 tylko w zakresie faktycznie opisanym w 11.
Lokalne checki AI/podobieństwa dopiero po ukończeniu całego rozdziału,
zgodnie z uzgodnionym workflow; nie uruchamiać ich dla samego planu.

## Końcowy blok: kierunki badań i dalszego rozwoju

Umieścić na końcu części merytorycznej, po ocenie implementacji i wynikach.
Przedstawić zwięźle możliwości rozwoju wynikające z obecnej architektury.
Wyraźnie rozdzielić zaimplementowane rozwiązania, hipotezy badawcze
i planowane rozszerzenia.

Robocze podpunkty:

1. **Dalsze kierunki badań.** Ogólnie zarysować pytanie o minimalny koszt
   modelu zachowującego wiarygodne porównanie polityk L4, wpływ uproszczeń
   na ich ranking oraz dobór poziomu szczegółowości eksperymentu.
   Sygnalizować potencjał; pełny program badań pozostaje osobnym zakresem.
2. **PDES.** Możliwość równoległego wykonywania jednego modelowanego świata,
   z zachowaniem przyczynowości i kolejności wymaganej przez model.
3. **Wiele niezależnych symulacji.** Równoległe wykonywanie serii
   eksperymentów lub środowisk treningowych. Oddzielić ten kierunek
   od podziału pojedynczej symulacji w PDES.
4. **Zewnętrzny control plane RL.** Rozważany proces w Rust komunikujący się
   z symulatorem przez IPC, konsumujący obserwacje i proponujący wagi LB.
   Krótko wskazać możliwość wykorzystania wielu środowisk, potrzebę spójnej
   identyfikacji przebiegów oraz uwzględnienia kosztu predykcji i uczenia.
5. **Dalsze uproszczenia i walidacja.** Profile Low/Medium, agregacja zdarzeń
   lub przepływów oraz możliwa adaptacja szczegółowości. Ns-3 pozostaje
   dopasowaną referencją; przyszły transfer kontrolerów i kalibracja hostów
   mogą korzystać również z pomiarów Linux/IPVS.

Zachować krótki, rzeczowy charakter tej części. Przyszłe przyspieszenie,
skuteczność RL i nowość naukową przedstawiać jako cele wymagające sprawdzenia.
Nie rozbudowywać jej do opisu nieistniejącej implementacji.

## Domknięcie rozdziału 4 — 2026-12-17

Podsekcje 4.9 i 4.10 wykonano razem. 4.9 ma 310 słów tekstu głównego
(strona 48), a figura 23 z podpisem zajmuje stronę 49. Przedstawia współdzielenie
zasobów przez sondy i TCP oraz różnicę między upływem timeoutu a zakończeniem
fizycznego przetwarzania. Domyślne ustawienia sprawdzono w implementacji:
próba co 2 s, deadline po 1 s, trzy porażki do wykluczenia, dwa sukcesy do powrotu.
Przykład czasu jest założeniem ilustracyjnym, nie nowym benchmarkiem.

4.10 ma 153 słowa tekstu głównego i tabelę 4 na stronie 50. Rozdziela model
symulatora od zakresu zmodyfikowanej, przypiętej referencji ns-3. Nie utożsamia
routera porównawczej topologii z load balancerem i nie rozszerza zgodności TCP
na wszystkie polityki LB, kolejki lub warunki przeciążenia. Historyczne wyniki
200 ms minimum RTO są jawnie oddzielone od obecnego defaultu 1 s.

Pięć niezależnych pełnych review obu podsekcji wspólnej V1: dziesięć werdyktów
PASS, bez wymaganych poprawek. Osiem celowanych istniejących testów sond
przeszło. Źródła i PDF skompilowano, strony 48–50 obejrzano, figurę również
w szarości. Cały PDF ma 70 stron; wcześniejszy tekst i figury bez zmian.
Zapis: `.repo-backups/thesis-reviews/2026-12-17-network-completion/`.
Po review uruchamiany jest cały uzgodniony zestaw kontroli rozdziału 4.1–4.10;
wejście, zakres, wyniki i ograniczenia mają oddzielne artefakty w
`.repo-backups/thesis-detectors/network-complete-2026-12-17/`.
Nie zmieniano runtime ani nie uruchamiano nowej macierzy ns-3. Bez commita.
Następny: rozdział 5, krótki opcjonalny model hosta (roboczo 2–3 strony),
z uzasadnieniem dodatkowego kosztu CPU, FIFO, przeciążenia i przykładem samplera.
Kontrole rozdziału 4 zakończono 17 grudnia na niezmienionym wejściu
3999 słów (SHA-256 daca36bd3ff51771cc5c592d18ab0460d9a3945a3943e54b4701bc29bb79ad01).
QuillBot v7.1.0: cztery części 0% / 2% / 0% / 0% według skali dostawcy.
Po braku odpowiedzi WSL wykonano pięć lokalnych narzędzi w opisanych wariantach
Windows, z BF16/eager CUDA dla Falcon. Nie deklarować równoważności numerycznej
z planowanymi środowiskami Linux. CopySpotter/text-matcher porównują cały tekst
z 18 publicznymi źródłami i 30 dokumentami projektu, bez dostępu do całej sieci
lub baz uczelnianych. Końcowe report.md/report.json i surowe wyniki są w
`.repo-backups/thesis-detectors/network-complete-2026-12-17/`.
Wyniki są omylnymi obserwacjami, nie zbiorczym werdyktem autorstwa/plagiatu.
Nie zmieniano pracy w odpowiedzi na etykiety narzędzi. Końcowy osobny audyt
artefaktów potwierdził zgodność źródeł/PDF z zamrożoną V1 i zachowanie wszystkich
wcześniejszych fragmentów i 46 artefaktów figur. Bez wymaganych poprawek.
Korekta autora: osie figury 23 podpisano „Virtual time (s)” zamiast „Time (s)”.
Etykieta ma dwie linie, żeby zachować czytelny odstęp od początku osi.
Grafika i PDF przebudowane; nadal 70 stron, figura na stronie 49. Zmiana
obejmuje wyłącznie etykiety wewnątrz rysunku: tekst pracy i dotychczasowe
wejście detektorów bez zmian, bez ponownych skanów. Zapis V2:
`.repo-backups/thesis-reviews/2026-12-17-network-completion/v2-axis-label/`.
Korekta V3 autora wyjaśnia konkretny efekt w Figure 23(b): odpowiedź na sondę
czeka we wspólnej kolejce RX, a jej przetwarzanie kończy się po deadline.
Usunięto nieprecyzyjne „shared queueing can prevent this”. Tylko jeden hunk
tekstu; wąskie review PASS, figura V2 bez zmian. 4.9 ma 320 słów na stronie 48,
PDF nadal 70 stron. Zapis `.repo-backups/thesis-reviews/2026-12-17-network-completion/v3-rx-wording/`.
Nowy zmieniony akapit z kontekstem (87 słów) jest kontrolowany oddzielnie w
`.repo-backups/thesis-detectors/rx-wording-2026-12-17/`. Nie przedstawiać
historycznego pełnego skanu 3999 słów jako skanu nowego pełnego źródła V3.
Pozostały tekst zachowany; bez benchmarków, zmian symulatora i commita.
Kontrole zmienionego akapitu ukończone: QuillBot i pięć narzędzi lokalnych.
Raport zachowuje dokładny zakres 87 słów i ograniczenia krótkiego wejścia;
wyników nie uogólniamy na cały nowy rozdział ani na autorstwo pracy.
Korekta V4 autora: zamiast „Expiry closes the logical attempt” piszemy jawnie,
że po timeout LB zapisuje tę próbę jako nieudaną i ignoruje jej późniejszą
odpowiedź. Usunięto sąsiednie powtórzenie o spóźnionym wyniku. Nie oznacza
to drain backendu. Kod rozdziela wynik próby, progi zdrowia i Draining.
PDF przebudowany: nadal 70 stron, 4.9 ma 317 słów na stronie 48, figura bez zmian.
Zapis `.repo-backups/thesis-reviews/2026-12-17-network-completion/v4-timeout-wording/`.
Nowa kontrola obejmuje zmieniony akapit z kontekstem (84 słowa), oddzielnie:
`.repo-backups/thesis-detectors/timeout-wording-2026-12-17/`. QuillBot nie wykonano
ze względu na jawny dzienny limit; poprzedniego wyniku nie wykorzystujemy.
Pozostałe historyczne raporty bez zmian. Bez zmian symulatora, benchmarków i commita.

Rozdział 5 wykonany w całości — 2026-12-17. Końcowa V2 ma 651 słów
z wprowadzeniem i podpisem, dwie podsekcje i jedną figurę 24. Strony 51–53,
cały PDF 72 strony. Pięć niezależnych pełnych review wspólnej V1:
cztery bez wymaganych korekt oraz jedna uwaga P4 o warunku dostępnych rdzeni
przy rozpoczynaniu kolejnego zadania po zakończeniu wcześniejszego. Poprawiona
V2 przeszła wąską kontrolę i kontrolę PDF, także grafiki w szarości.
Istniejące testy ./internal/host/... przeszły. Poza rozdziałem 5 tekst bez zmian,
wszystkie 48 wcześniejszych artefaktów figur zachowane.
Źródła, wersje i raporty: `.repo-backups/thesis-reviews/2026-12-17-host-model/`.
Cały tekst z podpisem sprawdzono pięcioma lokalnymi narzędziami w opisanych
wariantach Windows/GPU; metody, progi, pokrycie, daty ponownie użytych kontroli
i ograniczenia są w `.repo-backups/thesis-detectors/host-complete-2026-12-17/`.
QuillBot nie wykonano: aktualny dzienny limit wyczerpany, bez przypisywania
wcześniejszego wyniku. Nie zmieniano pracy w reakcji na etykiety narzędzi.
Bez zmian kodu symulatora, nowych benchmarków, commita i push.
Autorskie doprecyzowania V3 rozdziału 5 (2026-12-17): „core” oznacza
umowne stanowisko obsługi, bez modelu wnętrza procesora; „phase” oznacza
okres czasu wirtualnego z pełną lub ograniczoną dostępnością rdzeni.
Tylko dwa zatwierdzone hunki względem V2, wąska niezależna kontrola PASS.
Rozdział 671 słów, strony 51–53; cały PDF nadal 72 strony, figura bez zmian.
Zapis `.repo-backups/thesis-reviews/2026-12-17-host-model/v3-core-convention/`.
Nowy cały tekst z podpisem sprawdzono pięcioma lokalnymi narzędziami w
`.repo-backups/thesis-detectors/core-convention-2026-12-17/`.
Historyczny raport 651 słów zachowany. QuillBot nie ponowiono po wcześniej
zaobserwowanym wyczerpaniu dziennych pięciu skanów; nowa pusta strona
nie pokazała świeżego licznika, bez przypisywania starego wyniku lub
wykorzystania dodatkowego anonimowego limitu. Bez zmian symulatora i commita.

V4 rozdziału 5 dodaje na stronie 52 figurę 24 z osią czasu wirtualnego
i liczbą dostępnych rdzeni: 10 s przy 4 rdzeniach, potem 2 s przy 1,
powtarzane co 12 s. Wykres jest bezpośrednio pod wyjaśnieniem faz.
Dalej jest komentowany przykład backendu, rzeczywiście skompilowany
i zwalidowany, oraz odsyłacz do rozdziału 7 po szczegóły składni.
Przy pisaniu rozdziału 7 rozwinąć składnię `host.availability` i zmienić
zapowiedź „will explain” w 5.2 na odsyłacz do gotowego opisu.
Pięć nowych niezależnych pełnych review tej samej zamrożonej V1:
PASS, bez wymaganych poprawek. Dotychczasowa grafika obsługi to figura 25;
jej pliki i wcześniejszy tekst pracy zachowano. Rozdział nadal na stronach
51–53, PDF 72 strony. Zapis:
`.repo-backups/thesis-reviews/2026-12-17-cpu-phases/`.
Bieżące kontrole tekstu osobno:
`.repo-backups/thesis-detectors/cpu-phases-2026-12-17/`.
Bez zmian kodu symulatora, benchmarków i commita.

Wersja V4 z wykresem faz i przykładem przeszła pięć lokalnych kontroli
całych 738 słów prozy i obu podpisów; kod i wnętrza rysunków wyłączono jawnie.
V5 poprawia czytelność figury 25: kreskowanie po A i B obejmuje odpowiednio
10–15 i 11–15 µs, a C/D wykonują się równocześnie od 15 do 25 µs.
Paski „Waiting: 13/12 µs” i kontrfaktyczne „Without that pause” usunięto.
Pełna FIFO [C][D] przy E pokazuje brak wolnych miejsc w 12 µs.
Wąskie niezależne review kodu/tekstu/składu oraz UI: PASS.
Strona 52 z wykresem faz i kodem pozostaje identyczna; PDF nadal 72 strony.
Zapis: `.repo-backups/thesis-reviews/2026-12-17-host-blocked-starts/`.
Kontrole aktualnych zmienionych dwóch akapitów i podpisu (197 słów) osobno:
`.repo-backups/thesis-detectors/host-blocked-starts-2026-12-17/`.
Nie przedstawiać historycznego pełnego raportu V4 jako pełnego skanu V5.
Pięć lokalnych kontroli wskazanego fragmentu V5 ukończono, bez obcięcia
wejścia; QuillBot nie ponowiono po wcześniejszym limicie, bez nowego wyniku.
Bez zmian symulatora, benchmarków, commita i push.

## Rozdział 6 — zaakceptowany zakres i stan

Aktualny tytuł autora: **Load Balancing, Adaptive Control, and Backend Protection**.

Zachować krótki rozdział: nie powtarzać modelu hosta, kolejek sieciowych,
transportu sond ani pełnego opisu NAT/DSR/tunelu z 2.2. Tryby przypomnieć
odsyłaczem przy omawianiu wyboru backendu. RL w Rust, IPC i walidację
sim-to-real tylko zasygnalizować przy rozszerzalności polityk; rozwinięcie
zostawić do Conclusions and Future Work.

1. **6.1 Connection Mappings and Backend Selection — wykonane.**
   Rejestracja klienta a przypisanie backendu, pierwszy SYN, zapis przed
   przekazaniem i późniejsze odczyty. Indeks współdzielonym wskaźnikiem
   oraz poprawność wyszukiwania po wartości; obserwowane fazy, limity
   bezczynności niezależne od TCP i przegląd co 5 s wirtualnych.
2. **6.2 Weight Control and Feedback — wykonane.**
   Przed selektorami wyjaśniamy base/proposed/applied, manual/auto oraz
   wyliczenie limitów CPU/DATA/ACK i normalizację wag. Zachowano oba równania,
   listę symboli i przykład X/Y (50/100 tys. segmentów/s, wagi 0,5/1).
   Pięć polityk: static, latency/load-threshold i latency/load-feedback.
   Dostarczona obserwacja → propozycja → zdrowie/drain → zastosowana waga.
   Interwały, koszt raportów i decyzji, świeżość, brak danych oraz diagnostyka.
   Zegar real opisany jako eksperymentalny. Wzory bazowe nie są powtarzane.
   Nowy tekst V1: 422 słowa prozy bez przeniesionego wyliczenia i podpisów.
   Przykład trzech świeżych RTT80ms: próg40ms daje 1,1,0.25;
   feedback reference20ms/smoothing0.2 daje 0.85,0.73,0.634.
   Sprawdzono rzeczywiste polityki i siedem istniejących testów; bez benchmarku.
   Strony 57–60, tabele 5–6, figura 27. Zapis:
   `.repo-backups/thesis-reviews/2026-12-17-weight-control/`.
   Pięć pełnych niezależnych review wspólnej V1: PASS, bez wymaganych zmian.
   Końcowa kontrola zachowania treści, odsyłaczy i PDF: PASS.
   Doprecyzowano użycie istniejących sond health check przez polityki latency:
   brak dodatkowych sond, częstotliwość pochodzi z konfiguracji health check.
   Wąskie niezależne review i skład PDF: PASS, nadal 78 stron.
   Zapis: `.repo-backups/thesis-reviews/2026-12-17-health-probe-reuse/`.
3. **6.3 Backend Selection Algorithms — wykonane.**
   Dwanaście selektorów i przykład A/B przeniesione po omówieniu wag.
   Reguły, obliczenia oraz źródło/PDF dotychczasowej grafiki bez zmian.
   Definicja applied weight odsyła do 6.2. Strony 61–62, tabela 7 i figura 28.
   Wcześniejsze review i weryfikacja przykładów pozostają w:
   `.repo-backups/thesis-reviews/2026-12-17-lb-algorithms/`,
   `.repo-backups/thesis-reviews/2026-12-17-base-weight-formula/`
   oraz `.repo-backups/thesis-reviews/2026-12-17-weight-symbols/`.
4. **6.4 Backend TCP Admission and Protection — wykonane.**
   Około 250 słów: opcjonalne token buckets global/per IP przed CPU,
   limit półotwartych połączeń po CPU (domyślnie 100, zero znosi limit),
   SYN cookies przy przepełnieniu i źródła SYN-only. Mechanizmy są
   backendowe; nie ograniczają tabeli mapowań LB. Dodano źródło RFC 4987.

Aktualizacja kolejności — 2026-12-17: wagi i control plane są w 6.2,
selektory w 6.3. PDF ma 78 stron. Poniższe zapisy etapów są historyczne;
ich dawne numery i strony dotyczą zachowanych wersji sprzed zamiany.
Kontrole AI i podobieństwa po ukończeniu całego rozdziału 6; pozostała 6.4.
Bez zmian runtime, nowych scenariuszy, benchmarków, commita i push.

6.1 ma 367 słów prozy, wprowadzenie rozdziału i figurę 26; strony 55–56,
PDF nadal 72 strony. Pięć niezależnych pełnych review tej samej zamrożonej
V1: PASS. Drobne doprecyzowania i wyśrodkowanie grafiki w V2 przeszły
wąski końcowy recheck. Dwanaście istniejących testów mapowań PASS.
Poprzedni tekst i 52 wcześniejsze artefakty figur nie zmieniły się.
Zapis: `.repo-backups/thesis-reviews/2026-12-17-lb-mappings/`.
Przy pisaniu rozdziału 11 wyjaśnić decyzję o wskaźniku do ClientKey
i zmienić zapowiedź „will explain” w 6.1 na odsyłacz do gotowego opisu.
Kontrole AI i podobieństwa dopiero po całym rozdziale 6.
Bez zmian kodu symulatora, nowych benchmarków, commita i push.

Kolejne korekty autora do 6.1: przypis oznaczony gwiazdką przy pierwszym
ClientKey wyjaśnia współdzielony `*ClientKey` i odsyła do rozdziału 11.
Zdanie `do not move an existing connection` pogrubiono. Wąski review
obu zmian: PASS; materiały w
`.repo-backups/thesis-reviews/2026-12-17-client-key-footnote/`.
Po ukończeniu rozdziału 11 poprawić zapowiedź zarówno w tym przypisie,
jak i w akapicie o byKeyRef. Przy pełnej ekstrakcji rozdziału 6 do kontroli
tekstu zachować treść przypisu z `\footnote[1]`; lokalne grupowanie
`\fnsymbol` jest tylko formatowaniem i nie może usuwać jego tekstu.

Doprecyzowanie cleanupu: limit ciszy oznacza czas od ostatniego
obsługiwanego pakietu widzianego przez LB; każdy obserwowany stan ma
osobne ustawienie. Opisano cel usuwania starych mapowań i ich liczników.
IPVS porównano wyłącznie co do wygaszania stanowego i timerów per połączenie,
na podstawie przypiętego kodu Linux v6.12; przegląd co 5 s i semantyka
zera są ustawieniami naszego modelu. Dodano źródło 32.
Pięć niezależnych review tej samej wersji: PASS, bez wymaganych poprawek.
6.1 ma teraz 423 słowa głównej prozy, bez przypisu, wstępu i podpisu.
Tekst/grafika nadal strony 55–56, źródło na stronie 72, PDF 72 strony.
Zapis: `.repo-backups/thesis-reviews/2026-12-17-mapping-cleanup/`.
Bez zmian grafiki, runtime, nowych testów, benchmarków i commita.
AI i podobieństwo po całym rozdziale 6.

Autorskie doprecyzowanie założeń architektonicznych w 4.1: jeden klient
transferowy reprezentuje jedno źródło połączenia TCP. Nie otwiera wielu
połączeń równolegle ani nowego po zamknięciu; kolejne połączenie wymaga
osobnej instancji klienta. Udany handshake nie jest gwarantowany.
Dodano wyłącznie jeden akapit (44 słowa) na stronie 29. Wąska niezależna
kontrola względem implementacji i stron 29–30: PASS; figura 12 bez zmian,
cały PDF nadal 72 strony. Zapis:
`.repo-backups/thesis-reviews/2026-12-17-single-client-connection/`.
Pięć lokalnych kontroli objęło nowy akapit i następny akapit kontekstowy,
łącznie 70 słów; pełne historyczne skany rozdziału 4 nie są skanem nowej wersji.
Raport: `.repo-backups/thesis-detectors/single-client-connection-2026-12-17/`.
QuillBot bez nowego skanu po wcześniejszym limicie; bez odziedziczonego wyniku.
To kontrola zmiany w ukończonym rozdziale 4, bez włączania nowego rozdziału 6.
Bez zmian kodu, nowych testów, benchmarków i commita.

### Aktualizacja 2026-12-18 — sondy control plane niezależne od health checks

Na polecenie autora zmieniono implementację: `report-interval` wybiera rytm
dedykowanych prób latency lub raportów load. Health checks zachowują własne
ustawienia, a pomiary kontrolera nie zmieniają obserwowanego zdrowia.
Wspólne pozostają modelowane łącza, kolejki i CPU. Dokumentacja języka i aplikacji
opisuje osobne wyniki, stały timeout latency 1 s oraz pomijanie tyknięć, gdy
poprzednia próba nadal czeka. Interwał decyzji zachowuje dotychczasową semantykę.

Po testach runtime poprawiono 6.2: tabelę polityk, opis pomiarów i podpis
obserwacji na figurze 27. Pięć niezależnych pełnych review tej samej zamrożonej
wersji V1: PASS. Doprecyzowanie z poprzedniego dnia o ponownym użyciu health
probes jest historyczne; nowa wersja celowo je zastępuje. W 3.5 zaktualizowano
liczbę rodzajów zdarzeń 45 → 47, doliczając tick i timeout nowego właściciela.
Cały PDF nadal ma 78 stron. Kolejna do napisania pozostaje 6.4.

Przeszły pełne testy Go, 1106 testów frontendu i build frontendu. Kampania
10 scenariuszy przed/po zachowała pełną zgodność sześciu przebiegów static/load,
a dla czterech latency wynik transferów, bajty, przejścia zdrowia i powtarzalność.
Dodatkowy ruch sond latency jest celowy. Raporty:
`.repo-backups/control-latency-decouple-2026-12-18/` oraz
`.repo-backups/thesis-reviews/2026-12-18-control-latency-decouple/`.
Bez commita i push. Kontrole AI/podobieństwa dopiero po całym rozdziale 6.

Autorska przebudowa figury 27: trzy pasy z osobnymi wyzwalaczami — pomiar,
przeliczenie propozycji i wybór backendu. Na końcu małe drzewo aktualnego
zdrowia/drain. Przykład 1 → 0.4 → 0 wpisany w odpowiednie pola; usunięto
pętlę architektoniczną i osobny dolny pasek przykładu. Poszerzono opisy,
usunięto przecinającą je pionową linię i zwiększono romb oraz odstępy
przy etykietach Yes/No. Nowy podpis opisuje niezależny warunek dopuszczenia
backendu do nowych połączeń. Materiały i review:
`.repo-backups/thesis-reviews/2026-12-18-weight-decision-tree/`.
PDF nadal ma 78 stron; grafika i podpis na stronie 60. Bez zmian runtime.

### Domknięcie rozdziału 6 — 2026-12-18

Zmieniono tytuł rozdziału i krótkie zdanie wprowadzające. Dodano 6.4,
bez powtarzania TCP/CPU ani przypisywania LB niezaimplementowanych zabezpieczeń.
Pięć niezależnych pełnych review tej samej zamrożonej wersji: PASS.
Przeszły istniejące testy rate limits/handshake/SYN cookies i normalizacji
konfiguracji. Żadne źródło ani PDF istniejącej grafiki nie uległy zmianie.
Praca ma 80 stron; 6.4 jest na stronie 64, rozdział 7 zaczyna się na 65.
Starsze zapisy stron i oczekiwania na 6.4 powyżej są historyczne.

Po review sprawdzono cały rozdział 6: 2171 słów prozy, podpisów i przypisu,
bez zawartości tabel, wyświetlanych równań i etykiet diagramów. QuillBot
v7.1.0: trzy części 539/930/702 słowa, wyniki 3%/0%/1% „likely AI”.
Lokalnie wykonano Binoculars-CPU w opisanym wariancie zgodności SmolLM2,
CopySpotter i text-matcher. Oryginalny Binoculars/Falcon i Fast-DetectGPT
nie zostały wykonane — wcześniejszych modeli nie ma w cache.
Braku wyniku nie przedstawiać jako zera; nie uśredniać ocen różnych narzędzi.
Wersje, korpus, pokrycie, hashe, surowe wyniki i ograniczenia są w:
`.repo-backups/thesis-detectors/chapter6-v2-2026-12-18/`.
Wersja V1 pozostaje zachowana osobno. Eksport V2 usuwa pięć wartości
formatowania LaTeX z wejścia 6.2; nie zmienia treści pracy. Trzy lokalne
narzędzia uruchomiono ponownie na V2. W QuillBot powtórzono zmienioną część
6.2, a wyniki części 1/3 zachowano z potwierdzeniem identycznych hashy wejść.
Review/PDF: `.repo-backups/thesis-reviews/2026-12-18-backend-protection/`.
Tekstu nie zmieniano pod wyniki detektorów. Bez zmian runtime, commita i push.

### Rozdział 7 — zaakceptowany podział z 2026-12-18

Ten podział zastępuje wcześniejszy blok o języku i transpilatorze.
Kontrakt scenariusza i jego reguły należą do rozdziału 7; w rozdziale 8
omawiamy obsługę dokumentu w interfejsie i przepływ HTTP, bez ich powtarzania.
Przykłady mają być krótkie i samodzielne; nie kopiować całej referencji składni.

1. **7.1 — Purpose and Scenario Contract.** Cel opcjonalnego języka,
   objętość powtarzalnego JSON oraz granica między źródłem .lb a dokumentem
   scenariusza. Fixed i pełne states z kluczami czasu w nanosekundach od 0.
   Odróżnić konfigurację zasobów/obciążenia od działających połączeń, kolejek
   i liczników. Nie dodawać osobnego modelu wykonania dla języka.
2. **7.2 — Language Design and Basic Configuration.** Jeden krótki kompletny
   przykład: czas, balancer, dwa backendy i grupa klientów. Bloki, jednostki,
   domyślne wartości, grupowanie oraz profile jako sposoby ograniczania
   powtórzeń. Nie tłumaczyć ponownie działania TCP ani algorytmów.
3. **7.3 — Describing Changes in Virtual Time.** Osobny kompletny przykład,
   niezależny od 7.2: 100 klientów bazowych od razu (every 0ms), później burst,
   zwiększenie przydziału dostępnego pasma i zatrzymanie nowych przyjść burstu.
   Przydział jest zaplanowaną reakcją zewnętrznej infrastruktury z zapasem
   fizycznej przepustowości. Jedna krzywa łącznej liczby już utworzonych klientów
   zaczyna się od 100, rośnie podczas burstu do 170 i pozostaje na 170;
   nie utożsamiać tego z liczbą aktywnych połączeń. Polecenia at rozwijają się
   do pełnych stanów; zmiany są
   atomowe, a już działające połączenia pozostają.
4. **7.4 — Samplers in the Configuration Language.** Zwięzła deklaracja
   rozkładu, nadanie nazwy i przypisanie do obsługiwanego pola, najlepiej
   opóźnienia CPU albo propagacji. Pokazać parametry, jednostki i własne granice
   wartości. Wyjaśnić próbkowanie przy użyciu oraz seed/strumienie przez krótki
   odsyłacz do wcześniejszego opisu architektury. Tabela dostępnych samplerów,
   ich intuicji i przykładowego zastosowania, zweryfikowana z obecną implementacją.
   Nie przedstawiać t-Studenta jako ograniczonego na stałe do natywnego zakresu
   wykresu. Jeden praktyczny kompletny przykład użycia i ewentualnie zmiana
   przypisanego profilu w at. Nie powtarzać szczegółów implementacji ani pełnej
   referencji z dokumentacji; ta podsekcja ma wyjaśnić użycie w języku.
   Zweryfikowany katalog DSL: uniform, normal, exponential, gamma, student-t,
   beta, lognormal, pareto, weibull, triangular, bernoulli, poisson, weighted
   i empirical. Constant w JSON nie jest osobną deklaracją distribution
   w języku; stałą podaje się jako wartość skalarną. Rozróżnić distribution
   od sieciowego profile. Sama deklaracja rozkładu nie uruchamia próbkowania;
   trzeba przypisać go do pola przez use albo deklarację inline. Własne
   min/max są dostępne zależnie od rodziny; obcięcie rozkładu oznacza
   warunkowanie, a nie przycinanie wylosowanych wartości do końców przedziału.
   Dodatkowe polecenie autora: wykres gęstości uniform dla CPU-time 5–15 µs,
   w stylu ilustracji architektury. Wysokość 0.1 na µs, całe pole 1;
   dwa przedziały po 2 µs mają po 20% prawdopodobieństwa. Wykres analityczny
   przed konwersją do całkowitych nanosekund, a nie histogram z symulacji.
5. **7.5 — Transpilation Pipeline.** Źródło → tokeny z pozycjami → własny
   parser rekurencyjny → drzewo → sprawdzenie znaczenia i budowanie JSON.
   Rozwiązywanie nazw, dokładne jednostki, domyślne wartości i rozwijanie
   grup backendów. Grupy klientów pozostają generatorami. Analiza znaczenia
   jest połączona z budowaniem konfiguracji, nie osobnym formalnym przebiegiem.
   Diagram na jednym fragmencie; nie przypisywać wyborowi parsera
   nieprzeprowadzonych porównań z innymi narzędziami.
6. **7.6 — Validation and Diagnostics.** Przykłady błędów czasu, nazw,
   jednostek i nakładających się zmian. Pozycja błędu w źródle, walidacja
   lokalna i backendowa, zachowanie wcześniejszego dokumentu po nieudanym
   Apply. Compile and apply oraz Start to oddzielne czynności. Go przygotowuje
   plan z JSON i nie parsuje .lb. Tryb CLI z plikiem scenariusza czyta JSON;
   inne tryby CLI nadal obsługują zwykłe flagi.

Pełne katalogi słów kluczowych, limitów i rozkładów pozostają w dokumentacji.
Szczegóły edytora, komunikacji i wizualizacji należą do rozdziału 8.
Każda nowa podsekcja: pięć niezależnych pełnych review wspólnej zamrożonej
wersji, synteza, poprawki, ponowna kontrola poprawionych miejsc i PDF.
AI/podobieństwo dopiero po ukończeniu całego rozdziału 7.

**7.1 ukończone — 2026-12-18.** Dodano Purpose and Scenario Contract,
304 słowa bez nagłówka. Tekst i wpis spisu treści na stronie 65;
cały PDF nadal 80 stron. Pięć nowych niezależnych pełnych review tej samej
zamrożonej wersji V3: PASS, bez wymaganych poprawek. Skompilowano i obejrzano
PDF; brak nowych ostrzeżeń składu, niezdefiniowanych odsyłaczy i cytowań.
Zachowano tekst pozostałych rozdziałów i 58 plików źródłowych/PDF grafik.
Dowody i końcowy audyt:
.repo-backups/thesis-reviews/2026-12-18-scenario-purpose/.
Bez zmian runtime, nowych testów, detektorów AI/podobieństwa, commita i push.
Następne do napisania: 7.2 Language Design and Basic Configuration.

**7.2 ukończone — 2026-12-18.** Dodano Language Design and Basic Configuration:
273 słowa prozy bez nagłówka i jeden kompletny listing 25 linii. Podsekcja
zajmuje strony 66–67; cały PDF ma teraz 82 strony. Pięć niezależnych pełnych
review wspólnej zamrożonej V2: PASS. Dwie opcjonalne korekty językowe przyjęto
w V3 i sprawdzono niezależnie ponownie; brak dalszych wymaganych poprawek.

Listing wydobyto bezpośrednio z pracy, skompilowano istniejącym transpilatorem,
sprawdzono lokalną walidację, serializację i rozwiązane ustawienia. Istniejące
CLI Go uruchomiło wygenerowany JSON: koniec w 20 s czasu wirtualnego,
200 klientów, 200 ukończonych transferów, 2 000 000 potwierdzonych bajtów,
zero nieukończonych strumieni. Łącznie 57 asercji. Przykład nie używa profilu
sieciowego; opis jego pierwszeństwa sprawdzono w implementacji i dokumentacji.
Wersja listingu po korekcie prozy pozostała identyczna bajtowo.

Pozostały tekst pracy, w tym zaakceptowana przez autora końcówka 7.1,
oraz 58 plików źródłowych/PDF grafik są zachowane. PDF przebudowany
i sprawdzony wizualnie; brak nowych ostrzeżeń składu i odsyłaczy.
Raporty, przykładowe .lb/JSON, wynik CLI i końcowy audyt:
.repo-backups/thesis-reviews/2026-12-18-language-basics/.
Bez zmian runtime, publicznych presetów, benchmarków, commita i push.
AI/podobieństwo nadal dopiero po ukończeniu całego rozdziału 7.
Następne: 7.3 Describing Changes in Virtual Time. Rozszerzyć dokładnie
ten sam przykład, zgodnie z końcowym zdaniem 7.2; sprawdzić przejście
ponownie przy domykaniu rozdziału.

**Formatowanie listingu 7.2 — 2026-12-18.** Na polecenie autora dodano
podświetlanie tym samym parserem CodeMirror co w aplikacji, z paletą
jasnego motywu na białej stronie PDF. Między sześcioma deklaracjami jest
po jednej pustej linii: listing ma teraz 30 linii zamiast historycznych 25.
Źródło jest w papers/enginering-thesis/output/listings/baseline.lb,
a kolorowana reprezentacja LaTeX w baseline-highlighted.tex obok niego.
Przy rozszerzeniu przykładu w 7.3 korzystać z tego źródła, zamiast szukać
starego osadzonego verbatim w thesis.tex.

Tekst prozy bez zmian. Kompilacja .lb daje identyczny JSON jak wcześniejszy
zweryfikowany przykład; tekst skopiowany z PDF jest identyczny ze źródłem.
Cały listing mieści się na stronie 66, podsekcja nadal zajmuje 66–67,
PDF nadal ma 82 strony. Wąskie niezależne review kolorów, odstępów,
zgodności tekstu i składu: PASS. Generator, manifest i recheck:
.repo-backups/thesis-reviews/2026-12-18-listing-highlighting/.
Zachowano wszystkie 58 plików źródłowych/PDF grafik. Bez zmian runtime,
detektorów, commita i push.

**Historyczna wersja 7.3 rozszerzająca przykład 7.2 — 2026-12-19.** Zachowano
pogrubione „Each client represents one TCP connection”. Listing 7.2 ma teraz
35 linii: profile access definiuje 2 MB/s, a users wybiera go przez use access.
Oba kierunki dziedziczą 1 ms travel i queue 128. W 7.2 nie ma bloków at.
Podświetlanie obu listingów pochodzi z parsera CodeMirror aplikacji.

7.3 Describing Changes in Virtual Time zawiera 246 słów prozy i 16-liniowy
fragment rozszerzający dokładnie ten sam przykład. Zmiany w 5, 8 i 12 s tworzą
cztery kompletne stany razem z początkowym stanem w 0 s. Burst rodzi 70 klientów
od 5.0 do 11.9 s. Stop arrivals w 12 s nie usuwa już istniejących połączeń TCP.
W tym samym atomowym bloku przywracany jest limit egress LB.

Po uwagach autora i propozycji niezależnego UI agenta Figure 29 przebudowano
na dwa wyrównane wykresy ze wspólną osią czasu. Górny pokazuje nowych klientów/s
(10 stale i dodatkowe 10 podczas burstu), dolny limit egress 10 → 1 → 10 MB/s
na liniowej skali zaczynającej się od zera. To wejściowy harmonogram przyjść
i zadeklarowany limit, a nie liczba aktywnych połączeń ani zmierzony throughput.
Wcześniejszy diagram pasmowy jest historycznym artefaktem, nie wersją finalną.

Przykłady przeszły istniejący transpilator, lokalną walidację, roundtrip JSON
i uruchomienia CLI Go. Baseline: 200 utworzonych i ukończonych transferów.
Timeline: 270 utworzonych, 210 ukończonych i 60 nadal w toku przy końcu w 20 s.
Nie zakładać, że wszystkie transfery kończą się przed horyzontem eksperymentu.
Pięciu niezależnych reviewerów: finalnie PASS. Dwa pełne review V2 uzupełniono
kontrolą różnic V3; pozostałe trzy pełne review dotyczą finalnej V3. Siedem
plików raportów oznacza pięciu reviewerów, nie siedmiu.

PDF ma 84 strony: 7.2 na 66–67, 7.3 na 67–69, Figure 29 na stronie 69.
Zachowano wszystkie 58 wcześniejszych plików źródłowych/PDF grafik.
Tekst skopiowany z PDF jest identyczny z oboma źródłowymi listingami.
WSL zgłaszał HCS_E_CONNECTION_TIMEOUT; kompilację wykonano lokalnym przenośnym
Tectonic 0.17.0 z cache w .repo-backups/tex-tools. Nie zmieniano systemowego
PATH ani instalacji TeX. Zapis polskich znaków na okładce jako akcentów LaTeX
zachowuje poprawne widoczne dane autora i promotora. Treści pracy nie wysyłano.

Dowody, odtwarzalne uruchomienia, review, synteza i końcowy audit.py:
.repo-backups/thesis-reviews/2026-12-19-language-timeline/.
Bez zmian kodu runtime, presetów, benchmarków, commita i push. Detektory AI
i podobieństwa dopiero po ukończeniu całego rozdziału 7. Następne do napisania:
7.4 Transpilation Pipeline.

**7.3 — samodzielny przykład po uwagach autora, 2026-12-19.** To ustalenie
zastępuje wcześniejszy wariant rozwijający konfigurację z 7.2. Cały przykład
jest w listings/timeline-standalone.lb: 49 linii z własnym run, defaults, TCP,
balancerem, backendami, klientami i trzema blokami at. Grupa base tworzy 100
klientów w czasie 0 przez every 0ms, każdy z 1 MB danych. Grupa burst dodaje
klientów od 5 s co 100 ms; stop arrivals w 12 s kończy przyszłe przyjścia po
70 utworzonych klientach. Łącznie powstaje 170 klientów. W 8 s przydział
pasma egress rośnie z 1 do 10 MB/s. To zaplanowana reakcja zewnętrznego
zarządzania infrastrukturą z założonym zapasem fizycznej przepustowości,
a nie automatyczny przydział ani tworzenie nowej przepustowości przez silnik.

Figure 29 pokazuje skok grupy bazowej do 100 w czasie 0, jej płaską linię
i narastanie burstu do 70, osobno od limitu egress. To liczby już utworzonych
klientów, obejmujące ukończone transfery; nie liczba aktywnych połączeń.
Podsekcja ma 313 słów prozy bez kodu i podpisu. Pełny kod jest na stronie 68,
wyjaśnienie na 69, grafika na 70; podsekcja zaczyna się na 67. PDF ma 84 strony.
Przywrócono niepowiązany baseline 7.2 do 35 linii bez dodatkowego egress;
zmieniono tylko jego zdanie przejściowe, zapowiadające osobny przykład.
Starszy timeline-fragment nie jest już włączany do pracy.

Pełny samodzielny listing przeszedł istniejący transpilator, lokalną walidację,
roundtrip JSON i CLI Go: 170 utworzonych, 23 ukończone i 147 w toku przy
horyzoncie 20 s, bez błędów i ostrzeżeń. Nie wyciągać z tego przykładu
twierdzenia o gwarantowanym ukończeniu ani pomiaru poprawy przepustowości.
Dokładne czasy przyjść wynikają ze zweryfikowanego harmonogramu i kolejności
zdarzeń; raport potwierdza pełne zbiory ID, ale nie zawiera czasów narodzin.
Zachowano wszystkie 58 wcześniejszych plików źródłowych/PDF grafik oraz
2013 sprawdzonych plików projektu. Oba aktywne listingi kopiują się z PDF
identycznie z ich źródłami. Dowody, zamrożona wersja i audyt:
.repo-backups/thesis-reviews/2026-12-19-timeline-standalone/.

**Dalsza kolejność rozdziału 7 — ustalenie autora 2026-12-19.** Następne jest
7.4 Samplers in the Configuration Language: deklarowanie, przypisywanie,
parametry i granice oraz intuicyjny przegląd 14 rodzin z kodem. Na tym etapie
zapisano plan; treść 7.4 pozostaje do napisania. Dotychczasowy opis transpilatora
to teraz 7.5 Transpilation Pipeline, a walidacji 7.6 Validation and Diagnostics.
AI/podobieństwo dopiero po całym rozdziale. Bez zmian runtime, benchmarków,
commita i push.

**Zamknięcie review samodzielnej 7.3 — 2026-12-19.** Pięciu nowych
niezależnych reviewerów sprawdziło całą zamrożoną wersję, pełny listing,
Figure 29, podpis i zdanie przejściowe 7.2: wszyscy PASS, bez wymaganych
poprawek. Obejrzano strony 67–70, sprawdzono implementację i surowe dowody.
Wersja zamrożona candidate-v1 odpowiada build-v2 po usunięciu drobnego
przepełnienia linii we wstępie; wcześniejszy build-v1 jest historyczny.
Synteza i końcowy manifest są w review-synthesis.md oraz manifest.json
w katalogu 2026-12-19-timeline-standalone. Starsze recenzje wariantu
rozwijającego 7.2 nie są zaliczane do tych pięciu ocen.

**Drobna korekta Figure 29 — 2026-12-19.** Na polecenie autora linia base
zaczyna się bezpośrednio od punktu (0 s, 100 klientów), bez pionowego odcinka
od 0 do 100. Oś nadal ma początek w 0; dane burstu, przydział pasma, tekst,
podpis i listingi są niezmienione. PDF przebudowany, nadal 84 strony i Figure 29
na 70. Skupiona niezależna kontrola wyglądu i zachowania treści: PASS.
Dowody i audyt: .repo-backups/thesis-reviews/2026-12-19-timeline-start-at-100/.
Bez nowych uruchomień symulacji, detektorów, commita i push.

**Łączny wykres Figure 29 — 2026-12-19.** Autor doprecyzował, że chce jedną
krzywą 100 → 170, a nie dwie osobne serie grup. Górny panel pokazuje odtąd
sumę klientów: 100 od początku do 5 s, dokładne 70 przyrostów podczas burstu
i 170 od 11.9 s do końca. Oś liczby klientów ma skalę 0–200. Zaktualizowano
akapit odwołujący się do wykresu i podpis, bez zmian danych scenariusza.
Na kolejne polecenie usunięto zbędny napis „100 at 0 s” i jego strzałkę;
punkt początkowy na wysokości 100 pozostaje. Dolny wykres przydziału pasma
i pełny listing są zachowane. PDF przebudowany, Figure 29 nadal na stronie 70.
Dowody i skupione review: .repo-backups/thesis-reviews/2026-12-19-timeline-total/.
Bez nowych uruchomień runtime, detektorów, commita i push.

**7.4 ukończone — 2026-12-19.** Dodano Samplers in the Configuration
Language: około 650 słów prozy razem z przypisem (audyt: 656, bez tabeli,
listingów i podpisu), tabela wszystkich 14 rodzin, pełny 31-liniowy przykład
CPU oraz 8-liniowy fragment at. Zakres: scalar vs distribution, deklaracja
i use, inline, jednostki, własne min/max, obcięcie zamiast clippingu, floor
do nanosekund, chwila losowania przy rozpoczęciu pracy CPU, wpływ zmiany
na aktywne i oczekujące zadania oraz powtarzalność strumieni.

Na dodatkowe polecenia autora dodano Figure 30: gęstość uniform [5,15) µs
o wysokości 0.1 na µs, pole 1 i dwa podprzedziały po 2 µs / 20%. To własna
analityczna grafika wektorowa w stylu architektury, przed konwersją integer,
a nie histogram przebiegu. W tekście wywołanie sampler.Sample(rng) i prosta
intuicja odwrotności dystrybuanty: poziom 70% w uniform 5–15 µs odpowiada
12 µs. Normalny i t-Studenta używają warunkowych kwantyli i ewentualnej
bisekcji z tym samym celem prawdopodobieństwa. Odróżniono to od hipotetycznego
geometrycznego rejection sampling; przypis wyjaśnia pole 3, akceptację 1/3
i średnio 3 próby. Koszt rzeczywistych obliczeń pozostaje celem profilowania
w rozdziale 11; nie przedstawiono nowych wyników wydajnościowych.

Pięć niezależnych pełnych review wspólnej V1 znalazło tę samą jedną
nieścisłość: beta opisana jako sampler prawdopodobieństwa strat sugerowała
nieobsługiwane powiązanie DSL. Zmieniono przykład na obsługiwane opóźnienie
propagacji. Po korekcie i autorskich rozszerzeniach cała V2 została ponownie
przeczytana, a zmiany, nowa grafika i opis implementacji sprawdzone niezależnie
przez tych samych pięciu reviewerów: wszyscy PASS, bez dalszych poprawek.
To pięciu niezależnych reviewerów i dwa etapy, nie dziesięciu reviewerów.

Przykłady przeszły istniejący transpilator, lokalną walidację, roundtrip JSON
i dwa uruchomienia CLI Go. W obu: 20 klientów, 20 ukończonych transferów,
200000 potwierdzonych bajtów, 280 rozpoczętych/ukończonych prac CPU,
bez błędów i ostrzeżeń. Zmieniony wariant dodaje tylko stan w 1 s i wybiera
inline [20us,40us), początkowo pozostawiając [5us,15us). Raporty potwierdzają
pracę CPU i końcowy profil; nie zawierają poszczególnych próbek ani czasów
każdego service start. Nie przypisywać im takiego zakresu pomiaru.

Zamrożona finalna candidate-v2 odpowiada build-v3-uniform. Podsekcja na
stronach 71–75, Figure 30 na 72, tabela 8 na 74; PDF ma 90 stron.
Zaktualizowano jedno zdanie 2.5 na stronie 15: zamiast zapowiedzi późniejszych
wzorów odsyła do deklaracji i użycia w 7.4. Pozostały tekst pracy, 66 starych
plików grafik/listingów i 2013 sprawdzonych plików projektu zachowane.
Oba nowe listingi kopiują się z PDF dokładnie jak zweryfikowane źródła.
Źródła, wyniki, pięć review, pięć końcowych rechecków i audyt:
.repo-backups/thesis-reviews/2026-12-19-language-samplers/.

Bez zmian runtime, nowych benchmarków, detektorów, commita i push.
AI/podobieństwo po całym rozdziale 7. Następne: 7.5 Transpilation Pipeline,
potem 7.6 Validation and Diagnostics.

**Wyjaśnienie odwrotności i bisekcji — 2026-12-19.** Na polecenie autora
usunięto z 7.4 cały przypis o geometrycznym rejection sampling. Rozwinięto
mechanizm odwrotny: najpierw pole pod gęstością na lewo od danego czasu,
następnie odwrotne pytanie o czas dla wylosowanego poziomu prawdopodobieństwa.
Uniform 5–15 µs: 70% odpowiada 12 µs. Bisekcja pokazana przez kolejne środki:
10 µs daje 50%, więc zostaje 10–15; 12.5 µs daje 75%, więc zostaje 10–12.5.
Jest to ilustracja wyszukiwania, a nie algorytm całkowitoliczbowego uniform.
Dla normalnego i t-Studenta bisekcja jest fallbackiem po niefinitywnym lub
poza-granicznym wyniku funkcji odwrotnej. Cel prawdopodobieństwa się nie
zmienia i nie ma nowego losowania przy każdym podziale. Pozostawiono
odsyłacz do późniejszego profilowania w 11.

Tekst na stronach 72–73, PDF nadal 90 stron. Skupiona niezależna kontrola
zgodności z kodem, arytmetyki i składu: PASS. Źródła i audyt:
.repo-backups/thesis-reviews/2026-12-19-sampler-bisection/.
Bez zmian scenariuszy, grafik i runtime, nowych testów/benchmarków,
detektorów, commita i push.

**Zamknięcie 7.5 i 7.6 — 2026-12-19.** Na polecenie autora obie podsekcje
napisano razem i krótko: 422 słowa eksportowanej prozy z nagłówkami.
7.5 opisuje tokeny z pozycjami, parser rekurencyjny, drzewo składni,
sprawdzenie znaczenia podczas budowania konfiguracji, dokładne jednostki,
rozwijanie backendów i pełnych stanów oraz ten sam kontrakt JSON dla Go.
Zwięzły przykład `link 1MB` → 8 000 000 bit/s zastępuje planowany osobny
diagram. 7.6 rozróżnia błędy składni i znaczenia, podaje przykłady, wyjaśnia
lokalne mapowanie błędu do źródła, worker po 100 ms, odrzucanie starych
wyników i oddzielne Compile and apply / Start.

Pięciu nowych niezależnych reviewerów sprawdziło całość tej samej wersji
obu podsekcji. Zawężono zbyt ogólne zdanie o konfliktach zmian: dwie
komendy `set balancer egress` w jednym bloku konfliktują; dozwolonego
add-then-set nie zakazujemy. Skrócenie ostatniego akapitu 7.5 usuwa samotną
linię na kolejnej stronie. Skupiona końcowa niezależna kontrola: PASS.
Wykonano 29 istniejących testów (0 błędów) oraz pięć przykładów błędów
przez rzeczywisty transpilator. Nie sumować nakładających się zestawów
testów reviewerów jako dodatkowych unikalnych testów.

Nowe podsekcje na stronach 75–76, cały PDF nadal 90 stron. Kompilacja
lokalnym Tectonic z cache, bez nowych ostrzeżeń. Audyt potwierdza wyłącznie
wstawienie 7.5–7.6, zachowanie 141 plików dotychczasowych ilustracji/listingów
i 2013 plików projektu. Źródło końcowe:
`b3c611d32ef03003c3a2be2635573ad7ad4131f783952c168793f188005ecb25`.
Review, źródła, przykłady, renderingi i manifest:
`.repo-backups/thesis-reviews/2026-12-19-language-final/`.

Końcowy eksport całej prozy rozdziału 7 z nagłówkami i trzema podpisami ma
2175 słów; wyklucza kod listingów, komórki tabeli i etykiety ilustracji.
SHA-256: `de217d6f43b8a80560ec2cb987914e2318d3505a52fc8f6676cd3e649615a4d2`.
Kontrole i jawny zakres korpusu:
`.repo-backups/thesis-detectors/chapter7-final-2026-12-19/`.
QuillBot nie wykonano: automatyczna kontrola dwukrotnie odrzuciła wysłanie
niepublicznego tekstu, także po weryfikacji wcześniejszej zgody zapisanej
w thesis-style.md; uznała ten zapis za niewystarczającą autoryzację.
Edytor dostawcy nadal pusty (0 znaków), brak wyniku. Nie obchodzić blokady;
potrzebna nowa jawna zgoda autora na przesłanie tego rozdziału do QuillBota.
Szczegóły: `quillbot/status.json`. Bez zmian runtime, nowych benchmarków,
commita i push. Następny rozdział: 8, Frontend and Communication.

Lokalne kontrole końcowego eksportu ukończone. Binoculars-CPU w jawnym
wariancie zgodności SmolLM2: 11 ciągłych fragmentów, wszystkie 14 261 znaków,
bez obcięcia; wynik wymiarowo bezjednostkowy 1.1141507192091509 i etykieta
„Most likely human-generated”. Wynik nie jest prawdopodobieństwem ani
werdyktem autorstwa. CopySpotter i text-matcher porównały 24 własne dokumenty;
największe pokrycie jednego dokumentu 1.025% (`uniform.md`), jeden matching
span w text-matcher. Korpus zewnętrzny pusty: brak kontroli podobieństwa do
zewnętrznych publikacji. Oryginalny Binoculars i Fast-DetectGPT niewykonane
z powodu braku modeli Falcon. Ostrzeżenia zależności spowodowały kod 1
wrapperów PowerShell; kompletne surowe wyniki i artefakty zweryfikowano,
bez deklarowania zaobserwowanego kodu 0 natywnego Pythona. Niezależny audyt
integralności i pokrycia: PASS (`independent-audit.md` w katalogu kontroli).

**Korekta słownictwa autora — 2026-12-19:** w otwarciu 7.5
`hand-written parser` zastąpiono przez `custom parsers`. Lekko przestawiono
zdanie z `compileScenario`, aby uniknąć przepełnienia wiersza; innych zdań
nie zmieniono. PDF ponownie skompilowany, strona 75, nadal 90 stron,
bez nowych ostrzeżeń. Audyt: `.repo-backups/thesis-reviews/2026-12-19-custom-parsers/`.
Kontrole nowej wersji ograniczone do zmienionej 7.5; poprzedni pełny raport
rozdziału jest historyczny. QuillBot bez ponowienia, wcześniejsza blokada
i prośba o nową zgodę pozostają aktualne.
Skupione niezależne review: PASS. Trzy lokalne kontrole ukończone dla całej
prozy 7.5 (191 słów, bez obcięcia), kod wyjścia każdego narzędzia 0.
Wyniki: `.repo-backups/thesis-detectors/custom-parsers-2026-12-19/`.

## Rozdział 8 — plan wstępny i podział komunikacji, 2026-12-19

Ustalenie autora: rozdział Frontend and Communication opiera się na screenach
działającej aplikacji. Opis ma być krótki i pokazywać, jak korzysta się z
laboratorium. Nie powtarzać składni/transpilacji z 7 ani implementacji
persystencji i historycznych metryk, które należą do 9.

Nowsze ustalenie: szczegóły protokołów komunikacji przeglądarki z usługą Go
przenieść z architektury do osobnej podsekcji 8.3. Dotyczy HTTP/WebSocket,
nie symulowanego TCP opisanego w 4. Architektura ma pokazywać komponenty
i ich relacje abstrakcyjnie oraz odsyłać do 8.3. To na razie plan przeniesienia;
nie przepisywano jeszcze 2.1 i nie napisano nowych podsekcji 8 w thesis.tex.

1. **8.1 Experiment Workspace and Documentation.** Edytor języka i JSON,
   biblioteka scenariuszy, Compile and apply / Start oraz wbudowana
   dokumentacja języka, nawigacja i przykłady. Zrzuty edytora i dokumentacji.
   Wyjaśnić rolę tych narzędzi, bez drugiego tutoriala składni.
2. **8.2 Planned and Live Topology.** Konfiguracja w wybranym punkcie czasu
   kontra aktualny stan działającej symulacji. Wybór elementu i panel
   szczegółów. Dwa porównywalne zrzuty tej samej niewielkiej topologii.
   Planned topology wyświetla ostatni poprawnie zastosowany dokument,
   niezależnie od aktualnego runu; przesuwanie czasu nie uruchamia silnika.
3. **8.3 Browser–Backend Communication.** Praktyczny podział HTTP i
   dwukierunkowego WebSocket: walidacja/start i odpowiedź z run ID,
   pobranie definicji topologii oraz odczyt/usunięcie wyników przez HTTP;
   Stop i wybór obserwowanego zasobu oraz agregaty, szczegóły, status
   i odpowiedzi na polecenia przez WebSocket. Krótka tabela operacja /
   kanał / odpowiedź; run ID i request ID tylko w zakresie potrzebnym
   do wyjaśnienia skojarzenia odpowiedzi i odrzucania nieaktualnych danych.
   Bez katalogu wszystkich endpointów ani pełnych payloadów JSON.
   Planowany label: sec:browser-backend-communication.
4. **8.4 Live Updates and On-Demand Inspection.** Interwał publikacji
   `snapshots`, domyślnie 100 ms czasu rzeczywistego, ustawiany w scenariuszu
   przed Start. Oddzielić go od czasu wirtualnego i historii metryk z 9.
   Bieżące agregaty oraz szczegóły wybranego zasobu, oczekiwanie na kolejną
   publikację, loading state i zmiana wyboru. Nie powtarzać tu podziału
   kanałów z 8.3. Brak osobnego suwaka częstotliwości aktualizacji.

Docelowo około 600–750 słów po angielsku, trzy figury oparte na czterech
screenach (edytor, dokumentacja, planned/live jako jedna para) i mała tabela
komunikacji. Zrzuty rzeczywistej aplikacji, przycięte do omawianej funkcji,
spójna skala i kilka czytelnych oznaczeń. Dla live capture dodatnie speed,
żeby przebieg nie skończył się przed wykonaniem zrzutu; nie przedstawiać
samej prędkości odtwarzania jako parametru modelowanej sieci.

### Plan odchudzenia architektury przy pisaniu 8.3

- W 2.1 zachować rolę przeglądarki, usługi Go, rdzenia symulacji i bazy,
  rozróżnienie serwera aplikacji od modelowanych backendów oraz ogólne
  rozdzielenie sterowania, obserwacji i zapisu. Schemat komponentów pozostaje
  punktem orientacyjnym; podpis ma opisywać role połączeń.
- Z drugiego i trzeciego akapitu 2.1 przenieść konkretny podział walidacji,
  Start, Stop i inspection, run ID i rodzaje zwracanych komunikatów do 8.3.
  Szczegóły zapytań HTTP GET/DELETE z akapitu o historii także opisać w 8.3;
  przechowywanie i próbkowanie historii rozwinąć w 9.
- Zamiast szczegółów w 2.1 dodać krótki opis wymiany konfiguracji, poleceń
  i obserwacji oraz odsyłacz do sec:browser-backend-communication. Nie tworzyć
  nierozwiązanego odsyłacza przed powstaniem docelowej podsekcji.
- Zachować rozdzielenie właściciela stanu w 2.3: obsługa sieciowa przekazuje
  żądania, a zmienny stan symulowanych połączeń TCP należy do rdzenia.
  To decyzja architektoniczna, nie opis HTTP/WebSocket do ponownego rozwinięcia.
- Po napisaniu 8.3 przegląd obu miejsc razem: sprawdzić zgodność z kodem,
  brak powtórzeń i odsyłacze oraz skompilować PDF. Nowe podsekcje zgodnie
  z dotychczasowym cyklem pięciu niezależnych review; checki prozy po całym 8.
  Wcześniejsza blokada QuillBot i oczekiwanie na jawną zgodę pozostają aktualne.

### Rozdział 8 i migracja architektury — wykonane 2026-12-19

Napisano cały rozdział po angielsku: 8.1 workspace i dokumentacja, 8.2 planned/live
topology, 8.3 komunikacja HTTP/WebSocket, 8.4 publikacje i szczegóły na żądanie.
Około 463 słów prozy bez podpisów i tabeli; trzy figury z rzeczywistych screenów
aplikacji, wektorowymi oznaczeniami omawianych elementów i ujawnionymi
przycięciami. Dokumentacja ma powiększony fragment kodu. Planned/live pokazują
ten sam scenariusz, ale jawnie różne momenty; nie sugerować zgodności czasowej.

Szczegóły komunikacji przeniesiono z 2.1 do 8.3, a schemat systemu opisuje teraz
ogólne role. W 2.1 pozostaje odsyłacz do 8.3; w 2.3 zachowano zasadę jednego
właściciela zmiennego stanu modelu. Historia i persystencja mają odsyłacz do 9.
Nie powtarzano transpilatora z 7 ani implementacji zapisu z 9.

Pięciu nowych niezależnych reviewerów sprawdziło całość tej samej zamrożonej
wersji wraz z migracją i screenami. Po pięciu review poprawiono podpis markera
live i skrócono tekst dla lepszego składu. Skupiona końcowa kontrola: PASS.
45 istniejących testów kontraktu UI: PASS, 0 błędów. Bez zmian runtime,
nowych testów, benchmarków, commita i push; wcześniejsze zmiany projektu zachowane.

Końcowy PDF ma 94 strony. Rozdział 8 zajmuje strony 77–81; pusta 82 wynika
z dwustronnego szablonu. Źródło SHA-256:
`e25b4c9f39a6dc248ab0377c7aa88b8996b3a925367e489aac1e54684e568744`.
Audyt potwierdza zachowanie pozostałej prozy, wcześniejszych assetów poza
celowo zmienionym schematem systemu i 2013 plików projektu. Z pierwotnego
inwentarza wyłączono 1838 nietrwałych plików cache kompilatora Go.
Review, źródła screenów, manifesty, renderingi i audyt:
`.repo-backups/thesis-reviews/2026-12-19-frontend-communication/`.

Trzy lokalne kontrole ukończone z kodami wyjścia 0 dla całego eksportu zmian:
1014 słów, 7060 znaków, bez obcięcia. Eksport obejmuje również zmienioną
architekturę i podpisy, więc jest dłuższy niż sama proza rozdziału 8.
Binoculars-CPU w wariancie zgodności SmolLM2: wynik 1.1267834703127544,
etykieta narzędzia „Most likely human-generated”; nie jest to prawdopodobieństwo
ani dowód autorstwa. CopySpotter: trzy krótkie zgodności z własnym README,
maksymalnie 1.458% pokrycia przez jeden dokument. text-matcher: zero fragmentów.
Korpus zawiera wyłącznie osiem własnych dokumentów projektu; korpus zewnętrzny
pusty, brak oceny podobieństwa do zewnętrznych prac. Oryginalny Binoculars
i Fast-DetectGPT nadal niewykonane z powodu braku modeli. QuillBot bez próby
wysłania; wcześniejsza blokada i oczekiwanie na osobną jawną zgodę pozostają.
Raport i audyt lokalnych kontroli:
`.repo-backups/thesis-detectors/chapter8-final-2026-12-19/`.

## Rozdział 9 — plan wstępny i migracja zapisu z architektury, 2026-12-19

Ustalenie autora: rozdział krótki, podobny w naturze do 8. Wyjaśnić bufor,
osobnego workera i powody tej organizacji. Architektura pozostaje abstrakcyjna
z odsyłaczem do 9; szczegóły mechanizmu zapisu mają jedno główne miejsce opisu.
Na tym etapie tylko plan, bez pisania nowych podsekcji i zmian w thesis.tex.

Docelowo około 600–800 słów prozy po angielsku, mały przykład konfiguracji,
schemat zapisu przeniesiony z architektury, zwięzła tabela ról danych,
rzeczywiste screeny konfiguracji samplera w 9.1 oraz Results w 9.4.
Panel samplera pokazać w czytelnych wycinkach (edytor/zastosowanie i estymacja),
zamiast zmniejszać cały długi formularz do jednego nieczytelnego obrazu.
Nie powtarzać protokołów z 8, tutoriala języka z 7,
algorytmów silnika z 3 ani wyników eksperymentów przeznaczonych do 10.

1. **9.1 Recorded Data and Sampling.** Rozróżnić końcowe podsumowanie runu,
   historię wybranych zasobów i pomiary transferów. Na życzenie autora tu
   wyjaśnić także, jak napisać konfigurację samplera i gdzie ją ustawić
   w aplikacji. Mały kompletny przykład JSON, bez przepisywania katalogu pól:
   `metricsConfigVersion`, `limits.maxHistorySamples`,
   `limits.maxHistoryPayloadMiB`, `history`, `fields`, `everyVirtualSeconds`
   oraz `select` dla backendów/klientów. Wyjaśnić znaczenie każdego użytego
   pola na przykładzie wyboru backendów i kilku metryk. Limity dotyczą
   wspólnie rekordów historii i transferów; pojemność bufora jest niezależnym
   ustawieniem wewnętrznym, nie polem tego JSON-a. Brak sekcji wyłącza
   historię danego rodzaju endpointu; nie wyłącza pomiarów transferów.

   Screeny rzeczywistego panelu **Metrics sampler configuration** na stronie
   Simulation, pod kartą Scenario configuration: edytor JSON / wybór przykładu, Apply sampler configuration
   i Estimated recording size. Opisać: załadowanie przykładu tworzy draft,
   użytkownik edytuje pola, sprawdza estymację i stosuje konfigurację
   przyciskiem przed Start; same niezastosowane zmiany nie przechodzą do runu.
   Poprawny szkic odświeża estymację już przed Apply; przy niepoprawnym
   szkicu widoczna pozostaje estymacja ostatnio zastosowanej konfiguracji.
   Estymacja pokazuje przybliżony rozmiar rekordu, turę próbkowania i całość,
   z ostrzeżeniem o przekroczeniu budżetu; nie jest pomiarem rzeczywistego
   rozmiaru bazy ani obietnicą kompletnej historii. To oddzielny dokument
   od scenariusza i jego języka. Interwał historii jest w sekundach wirtualnych,
   np. `everyVirtualSeconds: 0.1` oznacza 100 ms czasu modelu. Nie jest
   to `snapshots` czasu rzeczywistego z 8.4. Dodatkowe
   próbki początku/końca krótkiego klienta również podlegają selekcji i limitom;
   nie gwarantować kompletności przy presji. Wspomnieć ograniczoną rotację
   klientów (256 slotów na turę), bez opisu pętli w kodzie. Sampler obserwacji
   nie jest samplerem rozkładu losowego z 7.4 i nie tworzy zdarzeń DES.

2. **9.2 Bounded Buffer and Background Writer.** Przenieść tu istniejący
   panel **(b) History recording and stored results** ze schematu architektury
   (Figure 1 / `figures/system-overview.tex`), zamiast tworzyć drugi równoległy
   schemat tego samego mechanizmu. Przedstawić go jako samodzielny rysunek,
   usuwając zależne od starej kompozycji „(b)”, „same ... as in (a)” oraz
   „Application interface from (a)”. Zachować przepływ simulation core →
   bounded queue → background writer → PostgreSQL i dolny tor dostępu do
   zapisanych wyników. Proponowany label: `fig:history-recording`;
   label podsekcji: `sec:bounded-buffer-and-background-writer`.
   Domyślny współdzielony budżet backendu 16 MiB, nie 16 MiB na
   endpoint ani gwarantowany limit całego procesu. Zaznaczyć, że kolekcja,
   kopiowanie i JSON nadal kosztują czas rdzenia; asynchroniczny jest dostęp
   do bazy. Dane są odłączone od żywego stanu modelu. Partia gotowa przy progu
   256 KiB, 1000 rekordów lub 100 ms czasu rzeczywistego od najstarszego
   oczekującego rekordu; zakończenie pozwala opróżniać resztę.
   Jawnie wyjaśnić, że asynchroniczny zapis nie daje nieskończonej przepustowości:
   przy bardzo małym interwale w konfiguracji z 9.1 i wielu wybranych zasobach
   nowe rekordy mogą powstawać szybciej, niż worker utrwala partie. Przebieg
   szybszy od czasu rzeczywistego dodatkowo zwiększa tempo napływu względem
   rzeczywistego czasu pracy bazy. Bufor może się wtedy zapełnić.
   Na jednym intuicyjnym przykładzie przejść od częstego zbierania danych do
   wzrostu zajętości bufora i reakcji aplikacji: rzadsze przyszłe pomiary
   czasu wirtualnego, pomijanie nowych rekordów przy braku miejsca lub
   dostępu do kolejki oraz jawne luki w historii. Obecna adaptacja sprawdza
   presję co 100 ms rzeczywistych: od 75% podwaja mnożnik interwału, przy
   25% lub mniej stopniowo go zmniejsza. Liczby można opisać w jednym zdaniu
   lub podpisie, bez rozwijania osobnej sekcji regulatora.
   Odróżnić tymczasową presję bufora od osiągnięcia limitu całego runu,
   które zamyka dopływ nowych rekordów. Nie twierdzić, że
   worker odczytuje bezpośrednio endpointy ani że model czeka na COMMIT.

3. **9.3 Persistence and Run Lifecycle.** Dlaczego PostgreSQL: trwałość,
   powiązanie konfiguracji i wyniku oraz zapytania do wybranej historii.
   Mała tabela ról `runs`, `metric_samples`, `transfer_measurements`; krótko
   odnotować manifest serii `experiment_series`, bez pełnego DDL i katalogu
   indeksów. Run powstaje przed końcem symulacji i jest finalizowany po
   opróżnieniu zapisu. Wyjaśnić deduplikację i ograniczone retry (trzy ponowienia,
   exponential backoff z jitterem), wspólny budżet historii także dla transferów
   oraz zachowanie po końcu, clear i restarcie. Limity uwzględniają zapisane
   i zarezerwowane rekordy; niepotwierdzony COMMIT zachowuje rezerwację.
   Nie utożsamiać powodzenia zapisu z powodzeniem symulacji ani kompletnością
   historii. Szczegóły edge case opisać zwięźle, bez drugiego rozdziału bazowego.

4. **9.4 Results and Metric Interpretation.** Jeden screen rzeczywistego
   zapisanego wyniku z oznaczonym podsumowaniem i rozwiniętą historią/metryką.
   Podsumowanie dostępne od razu; szczegóły dociągane po otwarciu, z loading
   state. Wyjaśnić znaczenie braku wybranych pól i niepełnego zapisu — brak
   danych nie jest zerem. Krótko wskazać źródło AVG/SUM oraz p95/p99 czasów
   transferów, odróżniając je od punktów historii zasobów; nie wyliczać
   percentyli transferu ze średnich snapshotów. Tempo wynika z różnic
   liczników i odstępu czasu, a procent strat wymaga odpowiadającego mu
   mianownika CPU lub sieci. Krótko odnotować eksport JSON/XLSX.
   Bez nowych wyników porównania
   algorytmów ani ponownego opisu HTTP/API z 8.3.

### Granice migracji z rozdziału 2

- **2.1:** zostawić rolę persystencji jako opcjonalnego, oddzielonego od modelu
  toru. Dodać konkretny odsyłacz do `sec:bounded-buffer-and-background-writer`
  w 9.2; nie zostawiać tylko ogólnego linku do rozdziału. Szczegóły rekordów,
  bufora i workera rozwinąć w 9. W architekturze zachować główny panel systemu
  (dotychczasowe (a)), a cały panel (b) przenieść do 9.2. Uaktualnić tytuł
  i podpis Figure 1 po usunięciu podziału (a)/(b). Nie zastępować panelu (b)
  kolejną wersją tej samej ścieżki zapisu. Jego rolę wyjaśni krótkie zdanie
  w tekście architektury z odwołaniem do nowej podsekcji i jej rysunku.
- **2.3:** zachować właściciela zmiennego stanu i przekazywanie odłączonych
  obserwacji. Konkretny bounded queue/background writer, kodowanie na ownerze
  i osobna gorutyna I/O przenieść do 9.2, a tu dać krótkie odwołanie do
  `sec:bounded-buffer-and-background-writer`.
- **8.4:** zostawić wyłącznie rozróżnienie live updates od recorded history
  oraz istniejący odsyłacz do 9. Nie rozszerzać ponownie tego opisu w 8.
- Przy pisaniu sprawdzić aktualną implementację, nie traktować starszych
  opisów E8 jako źródła ważniejszego niż kod. Zweryfikowane punkty wejścia:
  `simulator/internal/results/recording/{sampler,buffer,worker,retry,lifecycle}.go`,
  `metrics/{types,config,catalog}.go`, `storage/migrations/0002_results.sql`
  i `storage/results-query-sql.go` oraz komponenty Results na froncie.

Po napisaniu: pięć niezależnych pełnych review tego samego tekstu wraz
z migracją, poprawki, końcowa kontrola składu i kompilacja PDF. Lokalne checki
prozy po ukończeniu całego rozdziału; wcześniejsza blokada wysłania do QuillBot
pozostaje aktualna. Na etapie planu nie uruchamiać detektorów ani benchmarków.

### Korekta pełnej topologii w Figure 33 — 2026-12-19

Na uwagę autora „nie widać całej topologii” ponownie wykonano rzeczywisty zrzut
planned view tego samego scenariusza przy 20 s, po wybraniu API B i Fit View.
Poprzedni PNG sam nie zawierał wszystkich węzłów, więc poszerzenie przycięcia
nie wystarczało. Nowy `frontend-screens/planned-complete.png` pokazuje obie
grupy klientów, oba poglądowe agregatory, LB i wszystkie trzy backendy.
Cały graf jest teraz głównym panelem (a), z czytelnymi wektorowymi nagłówkami
kolumn. Oddzielny powiększony wycinek pokazuje identyfikację, dostępność
i stan administracyjny API B. Drobne dane kart grafu służą orientacji;
szczegóły omawiamy w powiększeniu. PNG nie poddawano edycji bitmapowej.

Usunięto poprzednią niepełną miniaturę grafu live. Sam nagłówek i pomiary
live pozostają tymi samymi wycinkami tej samej wcześniej zweryfikowanej
klatki (sample 868, 87.207216 s). Z prozy zmieniono tylko dwa otwierające
wiersze podpisu. PDF nadal 94 strony, cała Figure 33 i podpis na stronie 80;
8.3–8.4 nadal na stronie 81. Źródło SHA-256:
`6de3ff9e271ac628e821d64445b39ed02c6482ec3ef233a056105f93e2b6c9fc`.

Artefakty, historia wersji, manifest i skupione review:
`.repo-backups/thesis-reviews/2026-12-19-topology-full-view/`.
Nie uruchamiano nowej symulacji, testów, benchmarków ani detektorów tekstu
dla tej korekty ilustracji i podpisu; wcześniejsze raporty pozostają historyczne.
Zatrzymano oba własne serwisy pomocnicze. Bez zmian runtime, commita i push.
Skupione niezależne review końcowe: PASS. Audyt potwierdza zachowanie
2013 plików projektu, pozostałych assetów i całej prozy poza wskazanym podpisem.

### Czytelność oznaczeń 1–4 w Figure 33 — 2026-12-19

**Wersja odrzucona i cofnięta na polecenie autora.** Poniższy zapis jest
historią próby; aktywna ilustracja ponownie ma wygląd z korekty pełnej topologii.

Na uwagę autora „nie widać co jest zaznaczone 1,2,3,4” zastąpiono drobne
otwarte kółka wypełnionymi granatowymi znacznikami 6 mm z białym numerem.
Każdy znacznik ma bezpośrednio przy wycinku podpis: Planned timestamp,
Configured backend, Live sample, Observed metrics. Ujednolicono mocniejsze
ramki 1.1 pt i usunięto samodzielny numer 4 spod tabeli.

Powiększono natywne wycinki konfiguracji i próbki live do 12 cm. Wycinek
czasu planu nie zawiera zbędnego pustego obszaru po prawej, dzięki czemu
tekst jest większy; cała liczba nanosekund i interpunkcja pozostają widoczne.
Pełny graf zachowuje identyczny kadr i szerokość 15.7 cm. Oryginalne PNG,
wartości pomiarów i zakresy live nie zmieniły się. Podpis figury skrócono,
ponieważ oznaczenia są teraz wyjaśnione bezpośrednio na ilustracji.

Końcowy niezależny przegląd wizualny całej strony: PASS, bez nakładania,
uciętych danych ani regresji pełnej topologii. Figure 33 i podpis nadal
na stronie 80, PDF nadal 94 strony. Rendering strony 81 identyczny
z poprzednią wersją. Audyt: tylko zmiana podpisu i tej ilustracji;
2013 plików projektu oraz pozostałe assety zachowane.
Źródło SHA-256:
`b5db9fd50a456808d25a4d85a3803d930baf40fa922a08dd94c126b2603764af`.
Artefakty i manifest:
`.repo-backups/thesis-reviews/2026-12-19-topology-callouts/`.
Bez uruchamiania aplikacji, symulacji, testów, benchmarków i detektorów tekstu;
bez zmian runtime, commita i push. Wcześniejsze raporty tekstu są historyczne.

**Cofnięcie ostatniej zmiany — 2026-12-19.** Przywrócono dokładne źródło
i PDF Figure 33 oraz pełny poprzedni podpis sprzed przeprojektowania 1–4.
Zachowano wcześniejszą poprawkę pokazującą całą topologię. Ponownie skompilowano
pracę; cała wyodrębniona treść PDF i rendering strony 80 są identyczne
z poprzednią zaakceptowaną wersją. PDF nadal 94 strony. Źródło wróciło do
`6de3ff9e271ac628e821d64445b39ed02c6482ec3ef233a056105f93e2b6c9fc`.
Audyt i kopia odrzuconej wersji:
`.repo-backups/thesis-reviews/2026-12-19-topology-callouts-revert/`.
Plan rozdziału 9 i pozostałe zmiany pozostają zachowane; bez commita i push.

## Rozdział 9 — wykonanie całości, 2026-12-19

Na polecenie autora napisano cały **Metrics and Result Storage** po angielsku:
9.1 Recorded Data and Sampling, 9.2 Bounded Buffer and Background Writer,
9.3 Persistence and Run Lifecycle, 9.4 Results and Metric Interpretation.
Tekst wraz z nagłówkami i podpisami ma 785 słów. Rozdział zajmuje strony
83–87; strona 88 pozostaje pustą stroną szablonu przed kolejnym rozdziałem.
Cały aktualny PDF ma 98 stron.

Dodano kompletny przykład JSON wyboru backendów i trzech liczników,
wyjaśnienie wirtualnego interwału, wspólnych limitów historii i transferów,
niepełnego pokrycia oraz niezależności od aktualizacji live. Opis zapisu
obejmuje budżet pamięci 16 MiB, odłączone rekordy, progi partii, presję
kolejki, adaptację interwału, deduplikację i niepewne potwierdzenie COMMIT.
Tabela wyjaśnia role czterech tabel. Cykl życia rozróżnia wykonanie i zapis,
usunięcie runu z historią oraz zachowanie planów serii. Metryki rozróżniają
średnią próbek, tempo z różnic liczników, właściwe mianowniki strat
i percentyle dostępnych zakończonych faz transferu.

Schemat historii z dotychczasowego panelu (b) Figure 1 przeniesiono do 9.2
jako Figure 35. Architektura zachowuje abstrakcyjny opis oraz konkretny
odsyłacz do 9.2; nie powtarza szczegółów bufora i workera. Figure 34 pokazuje
rzeczywisty panel JSON/Apply i estymację. Figure 36 pokazuje zapisany wynik,
zapytanie o tempo backendu i wybrane kolumny p95/p99. Natywne wycinki są
opisane w podpisach; PNG nie były edytowane bitmapowo. Zaakceptowana
Figure 33 pozostała niezmieniona.

Screeny pochodzą z rzeczywistego lokalnego uruchomienia z PostgreSQL.
Jawnie pokazano Partial history: powodzenie zapisu nie oznacza kompletności
historii. Percentyle na ilustracji dotyczą 11 zapisanych faz handshake,
nie wszystkich utworzonych klientów. To demonstracja interfejsu, nie nowy
benchmark ani porównanie algorytmów. Własne serwisy pomocnicze zatrzymano,
zachowując dane; usług użytkownika nie zmieniano.

Pięć niezależnych pełnych review tego samego zamrożonego kandydata: PASS.
Po redakcyjnym skróceniu usuwającym pustą końcówkę strony wykonano skupione
review końcowe: PASS. Trzy istniejące pakiety testów metryk, zapisu i magazynu
przeszły. Audyt potwierdza zachowanie 2013 plików projektu, pozostałej prozy
i wcześniejszych assetów poza celowo zmienionym schematem architektury.
Kompilacja końcowa bez nowych ostrzeżeń składu i nierozwiązanych odwołań.

Źródło SHA-256:
`9a57876be607746c58cd423e167503d7f0d697a65b5103adf7cf29db9718bfd6`.
PDF SHA-256:
`b4088fa0c3a59404e25c532e39bc94ac07c23f571053c797c48390b5ce7c2438`.
Review, źródła pomiarów, manifesty i rendering:
`.repo-backups/thesis-reviews/2026-12-19-metrics-storage/`.
Do lokalnych checków przekazano finalny tekst rozdziału z podpisami oraz
zmienioną prozę architektury; raporty w
`.repo-backups/thesis-detectors/chapter9-final-2026-12-19/`.
Wcześniejsza blokada zdalnego wysyłania tekstu pozostaje aktualna.
Bez zmian runtime, nowych benchmarków, commita i push.

**Lokalne checki końcowe: zakończone.** Trzy dostępne narzędzia oraz audyt
przeszły z kodem wyjścia 0. Całość 1080 słów / 7557 znaków obejmuje rozdział
z podpisami i zmiany w architekturze; sześć ciągłych fragmentów bez obcięcia.
Binoculars-CPU (wariant zgodności SmolLM2, nie oryginalny Falcon): wynik
1.1376347541809082, etykieta narzędzia „Most likely human-generated”. To nie
jest prawdopodobieństwo ani ustalenie autorstwa. CopySpotter: 17 bloków
w pięciu własnych dokumentach, największe pokrycie względem jednego źródła
2.715%; text-matcher: zero dopasowanych zakresów w 14 własnych dokumentach.
Korpus zewnętrzny pusty; nie deklarować kontroli plagiatu w internecie ani
bazach uczelnianych. Oryginalny Binoculars i Fast-DetectGPT pozostają
niedostępne, z wynikami null. QuillBot: zero wysłań i ponowień.
Raport `local-report.md/json`, audyt `final-local-audit.json`: PASS.
Tekstu nie zmieniano pod etykiety detektorów.

## Rozdział 10 — podział roboczy i pełne macierze w załączniku, 2026-12-19

Proponowany podział: 10.1 Verification and Reproducibility,
10.2 Transport Comparison with ns-3, 10.3 Backend Selection Experiments,
10.4 Control Plane Experiments, 10.5 Interpretation and Limits.
Profilowanie, alokacje, GC i szybkość wykonania pozostają w rozdziale 11.

**Ustalenie autora: pełne macierze zamieścić w załączniku pracy**,
w czytelnym formacie, a w rozdziale 10 krótko wskazać ich lokalizację.
Załącznik roboczo nazwać **Complete Experimental Results**. Podzielić go
według kampanii: transport względem ns-3, algorytmy wyboru backendów
i control plane, stosownie do faktycznie przedstawionych eksperymentów.

- Składać jako tabele LaTeX, nie screeny Markdown ani listingi JSON.
  Długie tabele mogą przechodzić na kolejne strony z powtarzanym nagłówkiem.
- Grupować scenariusze i algorytmy; zbyt szeroką macierz dzielić na tabelę
  czasów/postępu oraz tabelę liczników pakietów/strat. Pozioma strona tylko
  tam, gdzie jest potrzebna do zachowania czytelnego rozmiaru pisma.
- Podać identyfikatory scenariuszy, jednostki, definicję procentowego rozjazdu
  i oznaczenia prób nieukończonych; brak wyniku nie może wyglądać jak zero.
  Każdy blok powiązać z wersją silników/profilu, konfiguracją i seedami.
- Pełne tabele odpowiadają ostatecznym kampaniom użytym w pracy.
  Historyczne etapy debugowania i surowe ślady pozostają artefaktami;
  JSON zachować jako maszynowo czytelny odpowiednik tabel.
- W głównym tekście umieścić wybrane wyniki i ich interpretację oraz krótkie
  zdanie z automatycznym odsyłaczem, np.:
  “The complete result matrices are provided in Appendix~\ref{app:complete-results}.”
  Szczegółowe podsekcje mogą odsyłać bezpośrednio do odpowiedniej tabeli.

Na tym etapie zapisano ustalenie w planie; załącznik i odwołania w thesis.tex
powstaną razem z rozdziałem 10, po wyborze i weryfikacji kampanii wynikowych.

### Zaakceptowane wyniki i sposób interpretacji

Autor potwierdził, że wskazane zapisane wyniki porównania z ns-3 są poprawne
i aplikowalne do tego rozdziału. Przyjąć je jako podstawę tabel oraz załącznika;
nie planować ponownej kampanii wyłącznie w celu przepisania wyników do pracy.
Zachować opis rzeczywiście użytych konfiguracji i profilu referencyjnego.

Rozdział ma być koncepcyjnie prosty: krótkie warunki eksperymentu, wyniki
i ich interpretacja. Dla każdej grupy prób stosować wspólny porządek:

1. Pytanie: co sprawdza ta grupa i jakie zachowanie przewidujemy?
2. Warunki: tylko parametry potrzebne do zrozumienia porównania.
3. Wynik: zwarta tabela albo wykres, z odsyłaczem do pełnej macierzy.
4. Interpretacja: co zaobserwowano, co to potwierdza i jakie znaczenie ma
   rozjazd dla wniosków z tego eksperymentu.

Wyniki odnoszące się do transportu interpretować jako dowody dotyczące
transportu w badanych warunkach. Przy wyjaśnianiu przyczyn korzystać
z zachowanych audytów i śladów; sama zbliżona wartość końcowa nie ustala
przyczyny ani identyczności przebiegu. Nie powtarzać opisów implementacji
TCP, architektury i metryk z wcześniejszych rozdziałów. Koszt rzeczywistego
wykonania i optymalizacje pozostają w 11.

## Rozdział 10 i załącznik A — wykonanie całości, 2026-12-19

Napisano po angielsku cały **Testing and Evaluation** według pięciu
zaplanowanych podsekcji. Treść zajmuje strony 91–97; 98 jest pustą stroną
szablonu. **Complete Experimental Results** jako załącznik A zajmuje
107–123. Rozszerzenie spisu treści przesuwa wcześniejsze części o dwie strony;
ich źródła i wcześniejsze ilustracje pozostają zachowane. Cały PDF ma 123 strony.

Rozdział prowadzi czytelnika przez pytanie, warunki eksperymentu, wynik
i interpretację. Trzy główne tabele obejmują granice weryfikacji, błędy czasu
transferu względem referencji i porównanie trzech polityk przy przeciążeniu CPU.
Dwa wektorowe wykresy pokazują zmianę pozycji NewReno w S15 oraz przydziały
i ukończone/oczekujące transfery dla RR, WRR i WLC. Jawnie zaznaczono koszt
ważonego przydziału w większej liczbie odrzuceń CPU i retransmisji.
Nie wyprowadzano twierdzenia o uniwersalnie najlepszym algorytmie.

Załącznik zawiera 18 tabel: katalog 20 scenariuszy, ich wspólny stan końcowy,
pełne 60 porównań transportu, 108 indywidualnych wyników routingu według seeda,
pięć wariantów archiwalnego porównania kontrolera, proponowane wagi i dziesięć
przypadków regresji niezależnych sond. W tekście są automatyczne odsyłacze
do Appendix A i tabel. Źródła tabel i dokładny JSON są w
`papers/enginering-thesis/output/tables/`; liczby nie pochodzą ze screenów.

Wykorzystano zaakceptowane zapisane wyniki, bez nowych przebiegów symulatora.
Referencja ns-3 jest jawnie zmodyfikowanym profilem `lb-reference-v1`.
Zachowano konfiguracje, seedy, jednostki, granice pomiaru, wersje i odstępstwa
od aktualnych wartości domyślnych. Zakończenie horyzontem nie jest stratą
pakietów ani błędem transferu. Wyniki przed zmianą źródła pomiarów latency
są odróżnione od późniejszych niezależnych sond. Tempo raportowania nie jest
utożsamiane z interwałem decyzji. Koszt wykonania fizycznego zostaje w 11.

Pięć pełnych niezależnych review tego samego zamrożonego kandydata: PASS.
Po doprecyzowaniu kadencji, pochodzenia asercji i interpretacji kompromisu
wykonano osobne skupione review końcowe: PASS. Wszystkie wartości tabel
i źródła wykresów zweryfikowano względem pierwotnych archiwów. Skład bez
nowych ostrzeżeń o przepełnieniu i nierozwiązanych odwołań; minimalny zmierzony
odstęp tekstu od stopki na 24 nowych stronach wynosi 19.27 pt.
Audyt zachowania 2013 plików projektu, 166 wcześniejszych assetów i pozostałej
prozy: PASS. Bez zmian runtime, nowych testów/benchmarków, commita i push.

Źródło SHA-256:
`27b1e22b064e5c61c901b1591ef667a19cf12f0597466558581d159bc2710b06`.
Załącznik TeX SHA-256:
`a868414c0991fd3262da322103f9c58b6a13f2b00f237dc257027f67db138db7`.
PDF SHA-256:
`822b05fd5a2ed06068cb0c8e8dc5a45d213d95fbc0f223fb4b40827122f6b19a`.
Artefakty, review, dane źródłowe i rendering:
`.repo-backups/thesis-reviews/2026-12-19-testing-evaluation/`.
Lokalne raporty tekstu:
`.repo-backups/thesis-detectors/chapter10-final-2026-12-19/`.
Zdalny skan pozostaje niewykonany zgodnie z wcześniejszą blokadą wysyłania tekstu.

**Lokalne checki rozdziału 10 i załącznika — zakończone.** Objęto cały nowy
tekst, nagłówki, podpisy tabel/wykresów i wzory; komórki tabel oraz etykiety
wykresów wyłączono z analizy językowej. Eksport ma 3840 słów / 25 671 znaków;
19 ciągłych fragmentów pokrywa go w całości, bez obcięcia. Poprawiono jedynie
eksporter wzorów (granice poleceń TeX przed indeksem dolnym), bez zmiany tekstu.
Trzy dostępne narzędzia, niezależna kontrola tokenizacji i audyt mają kod
wyjścia 0. Binoculars-CPU/SmolLM2: 1.1246436206918013, etykieta narzędzia
„Most likely human-generated”; nie jest to prawdopodobieństwo ani ustalenie
autorstwa. CopySpotter: 32 bloki w siedmiu własnych dokumentach, największe
pokrycie względem jednego źródła 1.241%; text-matcher: jeden zakres.
Korpus obejmuje 21 własnych dokumentów, bez korpusu zewnętrznego i bez
deklaracji kontroli baz uczelnianych/internetu. Oryginalny Binoculars
i Fast-DetectGPT pozostają null; QuillBot ma zero wysłań i ponowień.
Raport `local-report.md/json` i `final-local-audit.json`: PASS.
Nie zmieniano tekstu pod etykiety detektorów. Końcowy PDF i dane tabel
pozostają zgodne z zamrożoną, sprawdzoną wersją.


### Doprecyzowanie rozdziału 10 i załącznika — 2026-12-19

Ustalenie autora: Appendix A ma zawierać pełne tabele z dosłownie minimalną
interpretacją; skrócenie dotyczy załącznika, nie całego rozdziału 10. Usunięto
wskazane zdanie o anulowaniu starego uchwytu zdarzenia. W rozdziale 10 mają być
przykłady konfiguracji w naszym języku oraz, na początku porównania transportu,
rysunek topologii naszego modelu i referencji ns-3.

Przygotowano trzy zweryfikowane kompletnym kompilatorem źródła: transport S15,
nierówne zasoby backendów z WRR oraz load-threshold podczas spowolnienia CPU.
W PDF pokazujemy czytelne fragmenty z podświetlaniem CodeMirror; pełne pliki LB
oraz wygenerowane JSON są obok pozostałych listingów. Jawnie zaznaczamy, że
kontrolowane straty S15 dodaje osobny harness badawczy, nie składnia języka.
Zachowujemy historyczne ustawienia pomiarowe, w tym minimum RTO 200 ms.

Nowy wektorowy rysunek zestawia klient → static NAT LB → backend oraz klient →
router IPv4 → backend. To jedna topologia transportowa ze zmiennymi parametrami,
a nie test rozdzielania wielu klientów przez natywny LB w ns-3. Rysunek pokazuje
obie strony łączy, DATA/ACK, przepustowości i opóźnienie propagacji. Budżety LB
są nieograniczające, koszt host CPU pominięty. Liczby macierzy pozostają bez zmian.

Po składzie: pięć nowych niezależnych review zakresu zmian, skupione końcowe
sprawdzenie oraz lokalne checki finalnej prozy. Bez nowych symulacji i benchmarków,
bez przesyłania tekstu do usług zewnętrznych. Artefakty:
`.repo-backups/thesis-reviews/2026-12-19-evaluation-language/`.

**Zakończono zmianę — 2026-12-19.** Finalny PDF ma 120 stron. Rozdział 10
zajmuje strony 91–101; porównanie topologii jest na stronie 92 (Figure 37),
kolorowe fragmenty kodu na 93, 96 i 99. Appendix A ma teraz 10 stron (111–120),
zamiast 17, z zachowaniem wszystkich 18 pełnych tabel i 22 etykiet.
Pięć nowych niezależnych review oraz skupione final review: PASS. Jedyna
opcjonalna uwaga dotyczy pustego miejsca przy zachowanych w całości listingach
i podziałach podsekcji; nie ma brakującej treści ani nachodzenia elementów.
Nie zmieniono liczb ani danych wykresów. Audyt: 2013 plików projektu oraz
170 wcześniejszych assetów bez zmian. Bez nowych symulacji i benchmarków.

Trzy dostępne lokalne narzędzia i niezależna kontrola tokenizacji zakończyły się
kodem 0; audyt raportu: PASS. Objęto 2344 słowa / 15 795 znaków, w tym podpis
topologii i wyjaśnienia scenariuszy, z wyłączeniem kodu i komórek tabel.
12 ciągłych fragmentów pokrywa cały tekst. Binoculars-CPU/SmolLM2:
1.113629053036372, etykieta „Most likely human-generated” — nie jest to
prawdopodobieństwo ani ustalenie autorstwa. CopySpotter: 22 bloki w siedmiu
własnych dokumentach, największe pokrycie jednego źródła 1.616%; text-matcher:
jeden zakres. Korpus: 21 własnych dokumentów, bez korpusu zewnętrznego.
Oryginalny Binoculars i Fast-DetectGPT pozostają niewykonane/null. Zero wysłań
i ponowień do usług zewnętrznych. Tekstu nie zmieniano pod wyniki detektorów.

Źródło SHA-256:
`65986f17cf88a78162ac491ef43290f9298d60896218b5d067197f68493a928c`.
PDF SHA-256:
`14a01bf94e115473bb7cc1c80fa4a523fa30bb284cbebc12f3776005f6b60022`.
Niezmieniony JSON pomiarów SHA-256:
`d312e6a94eb1b33d11a81de2a61e3f90ef9a8f0394696afcbd5d664fd63d5568`.
Raporty tekstu:
`.repo-backups/thesis-detectors/evaluation-language-2026-12-19/`.
Bez commita i push.

### Cel porównania transportowego z ns-3 — 2026-12-19

Doprecyzowanie autora: prosta topologia z jednym połączeniem służy sprawdzeniu
modelu warstwy czwartej, konkretnie TCP: dostarczania danych, ACK, retransmisji
i wirtualnego czasu transferu. Jeden przepływ celowo izoluje transport od
wyboru backendu. Opis celu dodano przed topologią w 10.2.

W 10.5 zapisano, że szersze, dopasowane porównanie polityk load balancingu
przy wielu klientach oraz rzeczywistego czasu wykonania z ns-3 pozostaje
future work. Nie przekreśla to obecnych lokalnych testów polityk ani wstępnego
jednoprzepływowego pomiaru szybkości z Introduction. Dodać ten kierunek przy
pisaniu rozdziału Conclusions and Future Work; przypomnienie jest też w TeX.

Pięć nowych niezależnych skupionych review: PASS. Po review dodano „broader”
oraz jawne „The transport reference”, zgodnie z dwiema uwagami stylistycznymi.
Końcowe sprawdzenie autora zmian: PASS. Wszystkie dane, tabele, wykresy,
listingi, 2013 plików projektu i 170 poprzednich assetów bez zmian.
Skład bez nowych ostrzeżeń; finalny PDF ma 118 stron, cel na 92, ograniczenia
na 99–100, Appendix A na 109–118. Zmiana liczby stron wynika ze składu.

Trzy dostępne lokalne narzędzia tekstowe, kontrola tokenizacji i audyt: PASS,
kody 0. Tekst 2376 słów / 16 066 znaków; 12 fragmentów bez obcięcia.
Binoculars-CPU/SmolLM2: 1.106704334417979, etykieta „Most likely human-generated”
nie jest prawdopodobieństwem ani ustaleniem autorstwa. CopySpotter: 22 bloki
w siedmiu własnych dokumentach, największe pokrycie jednego źródła 1.593%;
text-matcher: jeden zakres. Korpus 21 własnych dokumentów, bez zewnętrznego.
Zero przesłań tekstu do usług zewnętrznych. Bez nowych symulacji i benchmarków,
bez commita i push.

Źródło SHA-256:
`4e8c07861d6bf55c29154713213f93c9e6ff224f8bd527b1b68ff21ed3348d17`.
PDF SHA-256:
`a78d0981d488de543052c1fbb55135a1e2d183ab890f4280ab2832d0d8492eb9`.
Review i materiały:
`.repo-backups/thesis-reviews/2026-12-19-transport-validation-purpose/`.
Raporty tekstu:
`.repo-backups/thesis-detectors/transport-purpose-2026-12-19/`.

### Założenie CPU referencji i komentarze scenariusza — 2026-12-20

W 10.2 pogrubiono „host CPU processing is bypassed”. Dopisano uzasadnienie:
standardowe węzły użyte w naszej referencji ns-3 nie mają modelowanego limitu
mocy CPU ani kolejki pracy CPU. Obsługa protokołu nie zużywa wirtualnego czasu
CPU, co odpowiada założeniu nieograniczonej mocy przetwarzania. Włączenie naszego
modelu hosta w takim zestawieniu dodawałoby ograniczenie bez odpowiednika
w referencji. Zastrzeżenie dotyczy tej konfiguracji, nie niemożności napisania
własnego modelu przetwarzania w ns-3 ani zerowego kosztu rzeczywistego wykonania.
Podano istniejącą referencję ns3-events [10], sprawdzoną w oficjalnym Manual
i lokalnym events.rst. Usunięto wcześniejsze zdublowane zdanie o pomijaniu CPU.

Na życzenie autora dodano siedem krótkich komentarzy do transportowego przykładu
języka: jednostki szybkości łącza, kontrolowane straty spoza składni, 44 MSS
w buforze odbiorczym i ssthresh, porównanie recovery bez SACK, początkowe okno
trzech MSS zgodne z referencją, historyczne minimum RTO 200 ms wobec obecnego
defaultu 1 s oraz odsunięcie FIN poza 30-sekundowy eksperyment.
Komentarze są też w kompletnym źródle. Podświetlanie wygenerowano rzeczywistym
parserem CodeMirror. Zachowano 28 wierszy i maksymalnie 60 znaków w wierszu.

Kompilator, checker i przyjęcie JSON potwierdzają niezmienione wartości:
pełne źródło przed i po komentarzach, opublikowany JSON i archiwalny S15/Reno
są semantycznie identyczne. Nie przeprowadzano nowych symulacji ani benchmarków.
Pięć niezależnych review zakresu łącznego i końcowy przegląd: PASS; wcześniejsze
review wyłącznie CPU zachowano osobno. Tabele, JSON wyników i topologia bez zmian.
Audyt zachowania 2013 plików projektu, 170 wcześniejszych assetów i 12 pozostałych
komponentów listingu/rysunku: PASS. Trzy zmienione pliki listingu dotyczą wyłącznie
komentarzy i ich kolorowania. PDF ma 120 stron; pogrubienie i uzasadnienie na 92,
komentowany przykład na 93. Skład bez nowych ostrzeżeń.

Trzy dostępne lokalne narzędzia tekstowe, kontrola tokenizacji i audyt raportu:
PASS. Zakres prozy: 2417 słów / 16 336 znaków, bez kodu i komórek tabel.
Brak przesłań tekstu do usług zewnętrznych. Bez commita i push.
Review i materiały:
`.repo-backups/thesis-reviews/2026-12-19-reference-cpu-scope/`.
Raporty tekstu:
`.repo-backups/thesis-detectors/reference-cpu-2026-12-19/`.
Źródło SHA-256:
`2241d147966c35eb89f04ce81cbbc3d7a327e20076ac37154590eafb71817418`.
PDF SHA-256:
`2ef91486facdfc5317a508567d2b5755ac960d0c277c1a0ac17bbbbb1b75c70a`.

### Prostsza nazwa narzędzia porównawczego — 2026-12-20

Na życzenie autora zmieniono „The separate research harness” na pogrubione
„The comparison test program” w 10.2, na stronie 93. Kolejne odwołanie w tym
akapicie brzmi „The program”. Pozostała treść, komentarze kodu, scenariusze
i wyniki bez zmian. PDF skompilowany i sprawdzony wizualnie; nadal 120 stron.
Pięć skupionych niezależnych review i końcowy przegląd: PASS.
Lokalne checki prozy i audyt: PASS; bez przesyłania tekstu do usług zewnętrznych.
Bez nowych symulacji, benchmarków, commita i push.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-comparison-program-wording/`.
Raporty tekstu:
`.repo-backups/thesis-detectors/comparison-program-2026-12-20/`.

### Położenie wykresu S15 w 10.2 — 2026-12-20

Autor wskazał, że Figure 38 (S15/periodic-20, porównanie TCP z ns-3) należy
do 10.2. W źródle była w tej podsekcji, ale opcja float [htbp] dopuściła
wyrenderowanie po nagłówku 10.3: nagłówek na stronie 94, wykres na 95.
Zmieniono wyłącznie opcję tego rysunku na [H], zgodnie ze sposobem użytym
już przy innych ilustracjach pracy. Teraz wykres, podpis i końcowy akapit
10.2 są przed nagłówkiem 10.3 na stronie 95. Nie zmieniano grafiki ani tekstu.

PDF nadal ma 120 stron. Sprawdzono strony 94–96, kolejność obiektów w finalnym
PDF oraz brak nowych ostrzeżeń składu. Pięć niezależnych skupionych review
i końcowy przegląd: PASS. Dane, tabele, scenariusze i wyniki bez zmian.

Cały tekst przekazywany do checków językowych zrekonstruowano w pamięci
ze źródła i finalnego pliku aux: jest bajtowo identyczny z poprzednim wejściem,
SHA-256 `eed5c11f86efba9dff8790e9531c8701bbcf41936c4410d8dab75f2a06002fda`.
Poprzedni raport lokalnych narzędzi dotyczy więc tego samego tekstu. Nie
wykonywano nowego skanu ani inferencji i nie przedstawiano ich jako ponowionych.
Raporty pozostają historyczne; nowy audyt dokumentuje zgodność wejścia oraz
nową lokalizację rysunku. Bez symulacji, benchmarków, commita i push.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-transport-figure-placement/`.

### Komentarze do wszystkich listingów — 2026-12-20

Na życzenie autora dodano wybrane krótkie angielskie komentarze do wszystkich
10 listingów drukowanych w pracy: pseudokodu silnika, przykładu CPU, bazowego
scenariusza, osi czasu, dwóch przykładów samplerów, konfiguracji historii oraz
trzech przykładów ewaluacji. Komentarze objaśniają nieoczywiste wybory; nie
opisują mechanicznie każdej linii. Zachowano jedną właściwość na linię.
W komentarzach i plikach towarzyszących zastąpiono „harness” przez „test program”.
Niezmieniony podpis Table 8 jest poza zakresem edycji listingów.

Wersje języka mają podświetlanie z właściwego parsera CodeMirror. Komentarze
powielono przy odpowiednich deklaracjach trzech pełnych źródeł z rozdziału 10.
JSON do importu (`metrics-sampler.json`) pozostał poprawny i niezmieniony;
w PDF pokazujemy osobny `metrics-sampler-annotated.jsonc`, z jednoznacznym
komentarzem nakazującym usunąć komentarze przed importem. Po ich usunięciu
obiekt jest identyczny z kanonicznym JSON. Nie zmieniano API ani frontendu.

Sprawdzono składnię 11 źródeł DSL i kompilację ośmiu kompletnych lub opakowanych
przykładów. Deklaracje oraz wartości ustawień przed i po są identyczne.
Wyjątek nazewniczy: dodanie komentarzy przesuwa pozycję anonimowego rozkładu
inline w źródle, więc zmienia jego generowany identyfikator. Porównanie jawnie
uwzględnia wyłącznie tę zamianę nazwy i jej referencji, zachowując całą definicję.
RNG CPU jest identyfikowany przez zasób i zjawisko, nie nazwę profilu; potwierdzono
to w `cpu-profiles.go` i istniejącym teście niezależności strumieni od nazwy.
Nie twierdzimy, że wszystkie surowe JSON mają identyczne nazwy techniczne.
Trzy pełne przykłady ewaluacyjne nadal generują swoje zapisane JSON.

Pięć niezależnych review zakresu i końcowy przegląd: PASS. PDF nadal 120 stron;
sprawdzono strony 25, 54, 68, 70, 73, 77, 85, 93, 95, 96, 99 i 100. Najdłuższy
listing skrócono o zbędne linie komentarzy do 49 wierszy. Brak overfull hbox/vbox;
pozostało wcześniejsze underfull hbox. Minimalny odstęp od stopki: 13.07 pt.
Wykres S15 nadal przed 10.3. Dane, tabele, rysunki i 2013 plików projektu bez zmian.

Proza poza kodem jest niezmieniona. Ponowna rekonstrukcja pełnego wejścia do
lokalnych checków rozdziału 10 i Appendix A jest bajtowo identyczna z poprzednim:
SHA-256 `eed5c11f86efba9dff8790e9531c8701bbcf41936c4410d8dab75f2a06002fda`.
Poprzedni raport analizy dotyczy identycznego tekstu; nie wykonywano nowej
inferencji/skanu. Komentarze kodu pozostają poza analizą prozy jak wcześniej.
Bez nowych symulacji, benchmarków, commita i push.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-listing-annotations/`.

## Podsekcja 11.1 — Measurement Method and Baseline, 2026-12-20

Napisano krótki angielski opis zakresu pomiaru: pełna modelowana droga
DATA+ACK z hostami i runtime/GC, bez frontendu, HTTP/WebSocket i zapisu SQL.
Rozdzielono pojedynczą wymianę DATA 1024 B + ACK od dłuższego benchmarku
50 klientów / 5 backendów, RR/Reno, stała usługa CPU 5 mikrosekund.
Wyjaśniono wyparcie cache danych, dwa około dziesięciosekundowe okna czasu
rzeczywistego, licznik rozpoczętych transmisji egress LB i przypięcie wątku.
Oddzielono konfigurację wirtualnych rdzeni od GOMAXPROCS oraz pomiar
przepustowości od profili CPU/alokacji. Krótko opisano flat/cumulative,
porównanie invariantów i rozdzielenie optymalizacji od późniejszych korekt TCP.

Pięć niezależnych review tego samego zamrożonego draftu: PASS. Doprecyzowano
brak rozkładów parametrów, przybliżony czas okien i alokacje na stercie.
Po zmianach sformułowań końcowe zdanie przeszło na następną stronę; skrócono
ostatni akapit i ponowna niezależna kontrola finalnego źródła/PDF: PASS.
Cała podsekcja mieści się na stronie 103; praca nadal ma 120 stron.
Dodano jedną referencję do oficjalnej dokumentacji Go Diagnostics.
Brak nowych ostrzeżeń składu, overfull i nierozwiązanych odwołań; pozostało
wcześniejsze underfull przy linii 1748.

Audyt potwierdza, że usunięcie nowej podsekcji i jej pozycji bibliograficznej
przywraca wcześniejsze źródło dokładnie. Dane ewaluacji bez zmian.
Nie uruchamiano benchmarków ani nowych symulacji. Checki AI/podobieństwa
pozostają odłożone do końca całego rozdziału 11. Bez przesyłania tekstu do
usług zewnętrznych, bez commita i push.
Źródło SHA-256:
`24cf885d037728a11f10f71a142600e0abd03736bc44e85ea45fcd03f5e73db1`.
PDF SHA-256:
`1ba8376d990e6a36c080e32560244b02345e41c11b91c10d0159dffebaf78ad7`.
Materiały i pięć raportów review:
`.repo-backups/thesis-reviews/2026-12-20-profiling-baseline/`.

### Dopiski do 11.1 — przypięcie wątku i opcjonalny host, 2026-12-20

Pogrubiono całe zdanie „The model thread is pinned to one logical processor.”
Dodano krótkie uzasadnienie: brak migracji między procesorami pomaga zachować
dane robocze w cache podczas dłuższego wykonania. Nie deklarujemy zmierzonej
poprawy cache hit rate ani gwarancji rezydencji. Dodano źródło Microsoft Learn.
Przy „modeled host queues” jest gwiazdka i przypis „If present: the host model
is optional and enabled in both benchmarks below.” Skrócono sąsiednie zdania,
zachowując warunki i jednostki pomiaru, aby całość wraz z przypisem została
na stronie 103. Strona 104 pusta; PDF nadal ma 120 stron.

Pięć niezależnych skupionych review i końcowy przegląd: PASS. Brak nowych
ostrzeżeń składu, overfull i nierozwiązanych odwołań. Audyt potwierdza zakres
wyłącznie 11.1 i nowej pozycji bibliograficznej; wcześniejsze części źródła
i dane ewaluacji bez zmian. Bez benchmarków, zmian runtime, checków
AI/podobieństwa, przesyłania tekstu do usług zewnętrznych, commita i push.
Źródło SHA-256:
`22fa334f8a2f7ab5ad7ebdd0b58573ec8d43f2b408f246ff52be6a39387612f4`.
PDF SHA-256:
`f4896cb98120b72aeb93641a0bacacf9d8f010dae46aab39be22623be475e374`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-model-thread-affinity/`.

## Podsekcja 11.2 — Reducing Allocations and Garbage Collection, 2026-12-20

Napisano zwięzły opis alokacji wywołanych przechwyconym stanem callbacków,
zastąpienia ich istniejącymi odbiornikami, rodzajami operacji i zapisanymi
argumentami. Wyjaśniono różnicę między escape a wyciekiem oraz fakt, że nie
każda closure alokuje. Dodano stabilne snapshoty emisji, niemodyfikujące
przekazywanie wskaźnika, kopię przy nowym CE i świeże snapshoty retransmisji.
Odwołanie do 3.5 zastępuje kolejny wykład o dispatchingu.

Figure 40 przedstawia historyczny wspólny etap OPT-A18–A20: usunięcie trzech
48-bajtowych środowisk callbacków i trzech 48-bajtowych jobów CPU pozostawia
dwa snapshoty po 128 B. Wynik na DATA+ACK: 8 → 2 alokacje i 544 → 256 B.
To dane zapisane w logu, nie nowy pomiar, aktualny rozmiar Packet ani profil CPU.
Podpis wskazuje `plan/architecture-plan.md`, identyfikatory etapów i brak
oryginalnych surowych plików. JSON rozróżnia przygotowanie 29 listopada od
pomiarów nocą 30 listopada. Zaznaczono retained capacity i brak rozstrzygniętego
zysku w zimnym pomiarze czasu. Nie przypisano osobnych zysków częściom kampanii.

Niezależna inwentaryzacja plików, z uwzględnieniem ignorowanych artefaktów,
nie znalazła dawnej pary profili CPU sprzed/po optymalizacjach. Zachował się
pojedynczy zestaw po optymalizacjach w `benchmarks/results/cleanup-check-cpu/`.
Późniejsze profile przed/po z kampanii poprawek TCP nie dokumentują usuwania
alokacji. Przy pisaniu 11.5 nie przedstawiać ich jako tej optymalizacji ani
nie odtwarzać flamegraphów z samych liczb. W 11.2 zastosowano wykres alokacji
z jawnie opisanym pochodzeniem. Dane, generator oraz PDF/SVG/PNG są w figures.

Pięć niezależnych review i ponowna kontrola końcowej wersji: PASS. Doprecyzowano
datę/proweniencję i wyśrodkowano grafikę względem strony zgodnie z konwencją
pracy. Całość wraz z wykresem jest na stronie 104; PDF nadal ma 120 stron.
Brak nowych ostrzeżeń składu, overfull i nierozwiązanych odwołań. 11.1 oraz
wcześniejsze źródło są niezmienione; audyt po usunięciu 11.2 i nowej pozycji
bibliograficznej przywraca poprzedni tekst dokładnie. Dane ewaluacji bez zmian.
Nie uruchamiano benchmarków, symulacji ani checków AI/podobieństwa.
Brak zewnętrznych przesłań tekstu, commita i push.
Źródło SHA-256:
`6c106d40032dcf696881cee79a8a5b54a822b54158dc49d4b7b97c43b7efc8df`.
PDF SHA-256:
`7abe28214d212a5bc7ebe34c07b9fc584e66d25c6a9f0fea055e84640d89a67f`.
Materiały i raporty:
`.repo-backups/thesis-reviews/2026-12-20-allocation-gc/`.

### Doprecyzowanie etapów alokacji i usunięcie wewnętrznego źródła, 2026-12-20

Autor wskazał, że nowszy Packet ma 48 B i w mikrobenchmarku na stertę trafiają
tylko DATA oraz ACK. Bezpośrednio sprawdzono zachowany `cleanup-check-cold`
summary: 96 B/op, 2 allocs/op, 1 DATA/op i 1 ACK/op. Potwierdzenie jest też
w późniejszym raporcie regresji TCP i w źródłowej asercji rozmiaru Packet 48 B.
Nie uruchamiano nowego pomiaru. Historyczne 8 → 2 / 544 → 256 B dotyczy
wcześniejszego wspólnego etapu pracy CPU, gdy snapshoty miały jeszcze po
128 B. Ten wynik jest zachowany w zapisie historii, bez dostępnego surowego
raportu; nie deklarować jego nowej niezależnej weryfikacji.

W 11.2 wyraźnie nazwano etap pośredni oraz pogrubiono nowszy wynik:
dwie alokacje i 96 B na DATA+ACK, po 48 B na snapshot. Wykres nadal izoluje
wcześniejszą zmianę CPU i ma niezmienione dane. Podpis wyjaśnia etap i późniejsze
96 B. Na wyraźne polecenie autora usunięto drukowaną ścieżkę wewnętrznego planu,
klauzulę Source oraz identyfikatory OPT. Wewnętrzna proweniencja pozostaje
w JSON i audytach; nie cytować plików planowania jako źródeł w pracy.

Pięć niezależnych skupionych review i końcowy przegląd: PASS. Całość pozostaje
na stronie 104, PDF nadal ma 120 stron. Zmieniono tylko końcowy akapit i podpis
11.2 oraz uzupełniono metadane; grafika i wcześniejsze części pracy bez zmian.
Brak nowych ostrzeżeń składu, benchmarków, symulacji i checków AI/podobieństwa.
Brak zewnętrznego przesyłania tekstu, commita i push.
Źródło SHA-256:
`2178cd958dc7d762c6d8572ae024a102215b9ec2dd7f6fd9692b55bb2847effb`.
PDF SHA-256:
`9d849482b81889bbdc2ade663f78f850b49fafe2e25592f1bee71212fd1774a1`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-allocation-scope-clarity/`.

### Figure 40 — trzy etapy i wyróżnienie DES we wstępie, 2026-12-20

Na polecenie autora poprawiono sam wykres: zamiast ogólnego Before/After
są trzy nazwane etapy: Before CPU refactor (544 B, 8 alokacji), After CPU
refactor (256 B, 2 alokacje) i After layout changes (96 B, 2 alokacje).
Ostatni słupek pokazuje dwa snapshoty po 48 B; etykieta i suma są pogrubione.
Wartości pierwszych dwóch etapów pozostają historyczne i niezmienione;
trzeci korzysta z zachowanego nowszego wyniku, nie z nowego benchmarku.
Zastąpiono ukośnik w sumach nawiasami i czytelniej nazwano legendę.
Generator ma wspólną skalę bajtową i weryfikuje sumy segmentów/obiektów.
Podpis i krótki wstęp do wykresu odpowiadają teraz trzem etapom. Skrócono
powtórzenia, zachowując całą podsekcję z grafiką na stronie 104.

Autor równolegle zmienił dwa fragmenty Motivation, wzmacniając nacisk na
wydajność i warstwę wizualizacji. Zachowano je bez samowolnej redakcji.
Na kolejne wyraźne polecenie autora pogrubiono istniejący fragment:
„Discrete-event simulation separates modeled time from execution time”.
Zmiana widoczna na stronie 7 PDF. W rozmowie zaproponowano tylko wygładzenie
dwóch niezręcznych sformułowań autora; nie wprowadzono go automatycznie.

Pięć niezależnych skupionych review wykresu: PASS. Końcowy przegląd finalnego
PDF, łącznie z pogrubieniem we wstępie: PASS. Praca nadal ma 120 stron;
brak nowych ostrzeżeń składu, overfull i nierozwiązanych odwołań.
Audyt odróżnia własną poprawkę 11.2 i żądane pogrubienie od dwóch równoległych
edycji autora. Dane ewaluacji bez zmian. Brak benchmarków, symulacji,
checków AI/podobieństwa, zewnętrznych przesłań tekstu, commita i push.
Źródło SHA-256:
`16eadc114baa286fe04bf295ac945ae938da22684c1ac6d439b1dfe18a5e1fdf`.
PDF SHA-256:
`af506a17d16694bb05d6d662a7f31dd9790107f3d0c38ea42b99b53c1c4edfa9`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-allocation-three-stages/`.

### GC pressure i pełny początek kampanii alokacji, 2026-12-20

Na życzenie autora krótko wyjaśniono, że szybkie tworzenie obiektów na stercie
może wywoływać częstsze cykle GC. Kolektor śledzi osiągalne obiekty i odzyskuje
pamięć nieosiągalnych, co wymaga pracy CPU także przy sekwencyjnym modelu.
Około 30% opisano jako dawny przybliżony odczyt wizualny obejmujący GC
i inne działania runtime, bez wyodrębnienia samego GC. To nie nowo zweryfikowany
pomiar rozłącznej kategorii CPU; pierwotny surowy profil jest niedostępny.
Zachowana obserwacja autora dotyczyła GC i runtime internals, nie samego GC.

Autor doprecyzował, że wykres powinien zaczynać się od pierwszej implementacji,
która alokowała około 2248 B na pakiet w dłuższym przebiegu. Poprzednie
544 → 256 B było jedynie etapem pośrednim. Figure 40 zastąpiono pełnym
zestawieniem w jednej jednostce: DATA+ACK, 4544 B / 85 alokacji na początku
oraz 96 B / 2 alokacje po optymalizacjach, po 48 B na snapshot DATA i ACK.
Nie podstawiać 2248 B za cały DATA+ACK i nie wyprowadzać 4544 przez mnożenie
ciepłej średniej. Początkowa wartość pochodzi z zapisu historii; końcowa ma
zachowany bezpośredni summary. Nie zrekonstruowano kategorii początkowych
85 alokacji. Słupki pokazują sumy na wspólnej liniowej skali od zera.

Tekst i podpis wyraźnie obejmują całą kampanię: delivery/callbacks, event
storage, CPU work i layout pakietu. Nie przypisano całego spadku jednemu
refaktorowi. Podpis podaje, że pomiary końców kampanii pochodzą z różnych dni.
Usunięto z aktywnego JSON stare globalne metadane pośredniego etapu CPU;
ich zapis pozostaje w wcześniejszych snapshotach. Brak drukowanej ścieżki
wewnętrznego planu. Wstęp i równoległe zmiany autora zachowano.

Wyjaśnienie GC miało trzy wstępne skupione review w katalogu gc-pressure;
końcowa połączona wersja GC i wykresu przeszła pięć niezależnych review oraz
finalny przegląd: PASS. Całość nadal na stronie 104, PDF nadal 120 stron.
Brak nowych ostrzeżeń składu, overfull i nierozwiązanych odwołań.
Brak benchmarków, symulacji, zmian runtime, checków AI/podobieństwa,
zewnętrznych przesłań tekstu, commita i push.
Źródło SHA-256:
`aad18334c1d398eca6d824e5ab1a3d36d96a55f9f2f097b74ff74d346ca3eca7`.
PDF SHA-256:
`6f7ec7b00992ca3907e18eadd9aa8840aeb263d7c1e682c8d3ae0561d379e332`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-allocation-campaign-baseline/`.

### Figure 40 — zachowanie etapów pośrednich, 2026-12-20

Na polecenie autora wykres obejmuje teraz cztery wybrane etapy iteracyjnej
optymalizacji: początek 4544 B / 85 alokacji, po ponownym używaniu miejsca
zdarzeń 544 B / 8, po refaktorze pracy CPU 256 B / 2 oraz po zmianach layoutu
pakietu 96 B / 2. Wszystkie wartości dotyczą jednego DATA+ACK w przybliżeniu
zimnego cache. Zachowano wspólną liniową skalę od zera i czytelne etykiety
zewnętrzne małych słupków; końcowy wynik to dwa snapshoty po 48 B.

To skumulowane punkty historii z różnych dni, nie osobne izolowane pomiary
zysku pojedynczych refaktorów. Nie odtworzono kategorii początkowych alokacji.
Wewnętrzny JSON zachowuje proweniencję i ograniczenia dostępności surowych
starszych wyników. Podpis nie drukuje źródeł z wewnętrznego planu. Wyjaśnienie
GC, kwalifikacja około 30% GC i runtime oraz edycje autora we wstępie bez zmian.

Pięć niezależnych review i końcowy przegląd: PASS. Cała podsekcja z wykresem
pozostaje na stronie 104, PDF nadal ma 120 stron. Dane ewaluacji bez zmian;
brak nowych ostrzeżeń składu, benchmarków, symulacji, checków AI/podobieństwa,
zewnętrznych przesłań tekstu, commita i push.
Źródło SHA-256:
`240830449f271465d3b549ed74823a2687830d4ee1bb69967c9f2f885a6a8247`.
PDF SHA-256:
`007a79ea8b091142bf395f7506f2bc5689a7f61f4bb44c76d78b23ea0ba9b219`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-allocation-iterative-stages/`.

## Podsekcja 11.3 — Event Storage and Timer Management, 2026-12-20

Na polecenie autora uproszczono 3.4 do architektury kolejki, indeksów,
uchwytów i generacji. Zachowano intuicyjny przykład sekwencyjnego starego
uchwytu oraz jego rysunek. Szczegóły naprawy korzenia, przechowywania zdarzeń
i przestawiania RTO przeniesiono do nowej 11.3. Dawna zapowiedź analizy
w rozdziale 11 została zastąpiona odsyłaczem do gotowej 11.3. Istniejący
dwupanelowy rysunek slotów i Floyda przeniesiono bez zmian; obecnie Figure 40.

11.3 opisuje reusable event storage, kopiec indeksów i odwrotną pozycję,
usunięcie Engine.byID przez slot+generację, analogiczne sloty kontekstów
dotarcia oraz przestawianie istniejącego DATA RTO. Deadline to Now()+delay,
gdzie delay wybiera TCP, również z uwzględnieniem ewentualnego ECN hold.
Silnik odnawia uchwyt i kolejność, zachowuje akcję/kontekst i naprawia kopiec.
Pozostają wyjątki braku timera, wyczerpania generacji i horyzontu przebiegu.
Floyd dotyczy dwufazowej naprawy po usunięciu korzenia, nie budowy kopca;
normalny retiming i pozostałe usunięcia zachowują zwykłą naprawę.

Mała tabela zachowuje trzy wybrane historyczne grupy wyników: buffer+index
heap 26/1408 B → 8/544 B na DATA+ACK; wspólne handles/RTO/arrival slots
1 062 960 → 1 562 923 LB egress packets/s, około +47% w dwóch parach;
unia downward-repair helpers 4,71% → 2,80% flat CPU samples w jednej parze
profilowanej. Nie przypisano izolowanych zysków częściom wspólnej zmiany
ani przyspieszenia całej aplikacji pojedynczemu profilowi. Pierwotne surowe
archiwa są niedostępne w tym checkoutcie; sprawdzono zapisane wyniki i ich
zgodność z kodem, bez deklaracji ponownego audytu surowych danych.
Szczegółowa proweniencja pozostaje w prywatnym evidence.json, nie w podpisach.

Pięć niezależnych pełnych review tej samej zamrożonej wersji wskazało dwie
odrębne korekty: doprecyzowanie delay przekazanego przez TCP oraz nazwanie
pomiaru Floyda jako CPU-profile zamiast heap-profile. Obie poprawiono
i ponownie niezależnie sprawdzono; końcowy przegląd i kontrola składu: PASS.
Nowa podsekcja z tabelą jest na stronie 103, przeniesiony rysunek na 104.
3.4 zajmuje strony 25–26 zamiast 25–28; cały PDF nadal ma 120 stron.
Audyt potwierdza zmiany źródła tylko w 3.4 i nowej 11.3, niezmienione
rysunki i dane ewaluacji oraz zachowanie równoległych edycji autora.
Brak nowych ostrzeżeń składu i nierozwiązanych odwołań. Bez zmian runtime,
nowych testów/benchmarków/symulacji, checków AI/podobieństwa, przesyłania
tekstu, commita i push. Detektory nadal dopiero po ukończeniu całego rozdziału 11.
Źródło SHA-256:
`d5f1a3a36dd41dd7045dd3ef7779953fd4c1012e4abddbe36e9df21dbd6a2961`.
PDF SHA-256:
`bf8322f53c3167611fbb844aafc6738cc237bb81d6677e0b1d822882182d8000`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-event-storage-timers/`.

### 11.2 — jawne przekazywanie wskaźnika do pakietu, 2026-12-20

Na polecenie autora zastąpiono „stable snapshot” prostym opisem: endpoint
tworzy obiekt pakietu i przekazuje wskaźnik przez łącza oraz balancer.
Zwykły hop odczytuje ten sam obiekt; późniejsza zmiana stanu TCP u nadawcy
nie zmienia pakietu w drodze. Zachowano wyjątek kopii przy nowym CE,
niezależność oznaczeń kopii fizycznych i nowe obiekty retransmisji.
Podpis Figure 39 mówi teraz „two 48 B packet objects”. Nie zmieniono liczb.
Regułę słownictwa zapisano w thesis-style.md; snapshot pozostaje terminem
dopuszczalnym dla odrębnych próbek telemetrii.

Pięć niezależnych skupionych review oraz końcowa kontrola: PASS.
Zmieniono tylko akapit i podpis w 11.2; cały fragment z wykresem pozostaje
na stronie 102, PDF nadal ma 120 stron. Bez nowych ostrzeżeń składu,
zmian runtime, testów/benchmarków/symulacji, detektorów, przesłań tekstu,
commita i push. Źródło SHA-256:
`d45bd2097348cef06fc29de74dca19d392faa68c3f2f10def908c0ff0dcd5337`.
PDF SHA-256:
`c09d47e92632826c9461b998ec5d765e0dbec9cd2cccf4d86c201c2c0146a70b`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-packet-pointer-wording/`.

### 11.2 — dalsze uproszczenie języka, 2026-12-20

Na uwagę autora przepisano ten sam akapit zwykłym językiem. Wprost opisuje
przekazywanie wskaźnika, kopię przed dodaniem oznaczenia przeciążenia ECN
(CE), pozostawienie innych pakietów bez zmian, nowe obiekty retransmisji
i fakt, że przesunięcie elementu kolejki nie przesuwa wskazywanego pakietu.
Zakończenie wyjaśnia utrzymanie obiektu przez wskaźnik zamiast abstrakcyjnej
frazy o Go references i moving FIFO entries. Reguła prostego słownictwa
została dopisana do thesis-style.md.
Pięć skupionych niezależnych review i kontrola końcowa: PASS. Zmieniono tylko
jeden akapit; liczby, rysunek, podpis i pozostałe źródło bez zmian.
Strona 102, PDF nadal 120 stron, brak nowych ostrzeżeń składu. Bez zmian
runtime, testów/benchmarków/symulacji, detektorów, przesłań tekstu, commita i push.
Źródło SHA-256:
`9b079e9c42976c77a4b46fb15f5253833762a981ef78da697457cd75a7fe50f6`.
PDF SHA-256:
`5d7998d8634a1f8f08f88c1a6ff43046fb48b0df9339861f6d48f28b46b07950`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-packet-plain-language/`.

## Podsekcja 11.4 — Compact Data and Cheaper Lookups, 2026-12-20

Napisano jedną stronę o układzie pól według wyrównania, ograniczeniu paddingu,
zwartych typach Protocol/TCPState i IPv4 oraz współdzielonym ClientKey.
Na polecenie autora pominięto opcjonalne dane SACK jako przykład optymalizacji.
Tabela 15 pokazuje odrębne historyczne etapy na amd64: Packet 80 → 72 B
po zmianie kolejności pól, ClientKey 40 → 16 B po numerycznym IPv4 oraz
Protocol i TCPState po 16 → 1 B. Wyjaśniono, że Packet 72 B nadal zajmował
klasę alokatora 80 B. Rozmiar struktury, klasa alokacji, żywa pamięć i wire
bytes nie są utożsamiane. Zakres kluczy przepływu do IPv4 jest jawny.

Zwykły pakiet współdzieli obiekt klucza nadawcy, traktowany jako niezmienny.
Wskaźnik jest kluczem mapy; identyczne pola pod innym adresem obsługuje
zachowany odczyt po wartości. Opis obejmuje wspólny Registration, kontrole
aktualnej instancji klienta/połączenia oraz dodatkowy koszt indeksów i GC.
Ścieżka fast64 jest przypisana do użytego Go 1.23.2, bez twierdzenia,
że mapy lub ich praca zniknęły. Dwa wcześniejsze odwołania w 6.1 prowadzą
teraz do gotowej 11.4, zamiast zapowiadać przyszły rozdział.

Wynik pozostałych indeksów C21 podano oddzielnie od wcześniejszego HasClient:
P32 1 599 040 → 1 714 119 LB egress packets/s (+7,20%, dwa procesy na wersję).
Zachowano również mieszany P2 z agregatem −1,96% i czterema procesami na wersję;
nie deklarowano ogólnego przyspieszenia. Pierwotne surowe archiwa są
niedostępne w tym checkoutcie, więc weryfikowano zachowane zapisy wyników,
nie nowe pomiary. Proweniencja jest w prywatnym evidence.json.

Uzupełniono bibliografię o przypięte źródła Go 1.23.2. Sprawdzono publiczny
Go specification, compiler mapfast, runtime map_fast64 i sizeclasses przez
konektor GitHub i zgodne lokalne źródła zainstalowanego Go 1.23.2.
Pięć niezależnych pełnych review tej samej zamrożonej wersji i końcowy
przegląd: PASS, bez wymaganych korekt. Nowa podsekcja i tabela zajmują stronę
105; PDF ma 124 strony po dodaniu treści, bibliografii i stronicowania szablonu.
Brak nowych ostrzeżeń składu i nierozwiązanych odwołań. Audyt przywraca
poprzednie źródło dokładnie po cofnięciu nowej 11.4, dwóch odsyłaczy 6.1
i zmian bibliografii Go; wcześniejszy tekst i dane ewaluacji bez zmian.
Bez zmian runtime, nowych testów/benchmarków/symulacji, detektorów,
przesyłania tekstu do usług zewnętrznych, commita i push.
Detektory AI/podobieństwa nadal dopiero po ukończeniu całego rozdziału 11.
Źródło SHA-256:
`9fecc8d436a99664b11598764aea4571d67f7d8407165e03193357e8b8b62d74`.
PDF SHA-256:
`33084e3f98a55a71ad0e2ac37a5ca626f5070231247fcc5e945c62c875d725ce`.
Materiały:
`.repo-backups/thesis-reviews/2026-12-20-compact-data-lookups/`.

### Korekty autora w 11.4 — 2026-12-20

Pogrubiono „its key is now the address”. Następnie na polecenie autora
zdanie o odczycie po wartości zmieniono na „We fall back to value-based
lookups in that case.” Usunięto dwa wskazane zdania o kontroli instancji
w kolejce oraz dodatkowej pamięci i pracy GC. To korekty tekstu pracy;
implementacja i zapisane wyniki pozostają bez zmian. PDF ponownie
skompilowany i sprawdzony: 11.4 nadal na stronie 105, 124 strony całości,
bez nowych ostrzeżeń składu. Audyty są w katalogach key-address-emphasis
i value-fallback-wording pod .repo-backups/thesis-reviews/.

### Table 15 — wyłącznie rozmiary typów, 2026-12-20

Na polecenie autora usunięto wiersz „Remaining pointer indexes” z PPS.
Tabela ma teraz jednoznaczne kolumny Type / Change / Before (B) / After (B)
i osobne wiersze Protocol oraz TCPState. Wszystkie wartości dotyczą
historycznego rozmiaru wewnętrznych wartości Go w bajtach, nie wire bytes
ani całkowitej pamięci. Podpis wyjaśnia odrębne etapy. Porównanie PPS
pozostaje w tekście; jego początek nazywa je późniejszym rozszerzeniem
indeksów, zachowując oddzielenie od początkowego współdzielenia klucza.
Skupione review redakcyjne i kontrola składu: PASS. Strona 105, PDF 124 strony,
bez nowych ostrzeżeń; poza tabelą zmieniono tylko powiązaną frazę o etapie.
Brak nowych pomiarów, zmian runtime, detektorów, commita i push.
Materiały: .repo-backups/thesis-reviews/2026-12-20-compact-size-table/.

## Podsekcja 11.5 i Appendix B — ukończone, 2026-12-20

Dodano Results and Remaining Limits na stronie 106. Jedna tabela i krótki
tekst podsumowują historyczne końce kampanii: 289 016 → 1 714 119 pakietów/s
(5,93×), 2248,01 → 48,0012 B na przekazany pakiet, około 42 → 1 alokacji,
spadek częstości cykli GC oraz ich pauz. Zimny DATA+ACK pozostaje odrębną
jednostką: 4544 → 96 B oraz 85 → 2 alokacje. Wyniki pochodzą z różnych dni;
nie udają nowej parowanej serii A/B. Późniejsze pomiary po poprawkach TCP
na Go 1.26.5, wynik −5,03% przy P32, koszty samplerów i cofnięty Packet32
są opisane osobno. Hardware counters pozostają dalszym kierunkiem;
pprof CPU time nie jest liczbą cykli procesora. Historyczne 7,86× względem
ns-3 nadal dotyczy konkretnego pojedynczego transferu z wyłączonym CPU hosta.

Appendix B zawiera 38 tabel, 405 wierszy danych, na stronach 125–147:
warunki, 34 etapy, zimne wymiany, dłuższe przebiegi, pamięć i GC, wszystkie
zachowane ujemne/początkowe podserie, GOMAXPROCS, diagnostykę CPU,
próby schedulerowe i pamięciowe, rozmiary typów, samplery, późniejszą
regresję TCP i historyczny wynik ns-3. Braki są jawnie NR; nie odtworzono
nieistniejących pomiarów ani brakujących dawnych surowych profili. Dawne
archiwum raw jest niedostępne i zostało to napisane. Bez komentarza
interpretacyjnego poza koniecznymi definicjami, jednostkami i warunkami.
JSON zachowuje oryginalne fragmenty i proweniencję, a renderer odtwarza
TeX dokładnie. Prywatne plan/architecture-plan.md nie jest drukowane
jako akademickie źródło. Odsyłacz w 7.4 prowadzi już do gotowego 11.5.

Pięć niezależnych review tego samego zamrożonego źródła i końcowy przegląd:
PASS, bez wymaganych korekt. Wcześniejszy tekst poza odsyłaczem 7.4
i dane Appendix A zachowane. PDF ma 147 stron; brak nowych ostrzeżeń
składu i nierozwiązanych odwołań. Opublikowany lokalny PDF jest identyczny
z ocenionym build-final. Nie zmieniano runtime ani nie uruchamiano nowych
testów, benchmarków i profilerów. Bez commita i push.

Po ukończeniu całego rozdziału wykonano lokalne checki 1541 słów tekstu,
wszystkich nagłówków, przypisu i podpisów; treści tabel i liczbowy Appendix B
mają osobny audyt. Poprawiono ścisły eksporter tak, aby zachowywał
O(log n); nie zmieniano tekstu pod detektory. Osiem chunków bez truncation,
pełna rekonstrukcja i niezależny audyt tokenizera: PASS. Binoculars CPU
z zastępczym SmolLM2 daje score 1,1380954533815384 i etykietę
Most likely human-generated; to niewyskalowana heurystyka, nie oryginalny
Falcon ani prawdopodobieństwo autorstwa. CopySpotter/text-matcher:
30 własnych referencji — największe pokrycie jednego pliku 1,12%,
1 dopasowany span; 8 plików Go 1.23.2 — 0,498%, 0 spanów text-matcher.
To ograniczony lokalny korpus, nie sprawdzenie baz prac ani całej literatury.
Wszystkie uruchomione narzędzia i audyt zakończyły się kodem 0 bez timeoutów.
Oryginalny Binoculars i Fast-DetectGPT pozostają niedostępne bez modeli;
QuillBot nie był uruchamiany po wcześniejszym odrzuceniu wysyłki tekstu
przez automatyczny review. Bez zewnętrznego uploadu, retry lub pobierania modeli.

Źródło SHA-256:
`4f53a9023f2934f9b94cd39ea4c3a0cc97b30c4e8c946a2c3b50e1c4fa9fa35a`.
PDF SHA-256:
`5defd9d8ac07b90150297d961012b81ba52a6f65ceb1716aa1a49e52953a3fd7`.
Tekst checków SHA-256:
`6317c34d7abf6ee48bfae635e3c2e499b467b146d2b6f71d8b4427692df56075`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-performance-results/;
checki: .repo-backups/thesis-detectors/profiling-optimization-2026-12-20/.
Hash planu zapisany w proweniencji danych dotyczy wersji przed tym wpisem;
jej kopia znajduje się w katalogu before audytu, a fragmenty wyników w JSON.

### Odsyłacz do wyjaśnienia bisekcji — 2026-12-20

Przy „bisection ran” w 11.5 dodano „see Section 7.4”. Nowa kotwica
par:sampler-bisection prowadzi bezpośrednio do wyjaśnienia fallbacku
w akapicie na stronie 72, zamiast na początek całej sekcji 7.4.
Nie zmieniono opisu algorytmu, wyników, tabel ani pozostałego tekstu.
PDF ponownie skompilowany: 147 stron, 11.5 nadal na stronie 106,
bez nowych ostrzeżeń składu i nierozwiązanych odwołań. To redakcyjne
uzupełnienie odsyłacza; nie ponawiano pomiarów ani detektorów.
Poprzednie checki zachowują własną zamrożoną wersję i proweniencję.
Materiały: .repo-backups/thesis-reviews/2026-12-20-bisection-reference/.
Źródło SHA-256:
`c52171322813c1483aeb5728ffda130b33f0dbfdfa23a061fc0dd8ee49ba82d6`.
PDF SHA-256:
`47968a1638dc6fb0cd70d1b9a137d1373a707e43c6fe9b450e91ac99b488d882`.

### Skrócenie 11.5 — 2026-12-20

Na polecenie autora usunięto z głównego tekstu jedno zdanie o cofniętym
eksperymencie Packet32 i wyniku −3,33%. Bez innych zmian treści,
wyników i danych tabel. PDF ponownie skompilowany: 147 stron,
11.5 na stronie 106, bez nowych ostrzeżeń. Nie ponawiano pomiarów
ani detektorów dla samego usunięcia zdania. Materiały:
.repo-backups/thesis-reviews/2026-12-20-remove-packet32-mention/.
Źródło SHA-256:
`df03400c35e3535a02a9d06529a1289005bfcf0e33840e17524c056b6bc667d9`.
PDF SHA-256:
`c3c706f080a61f09e3e7842896119c341119eec1f1eb5cff28cd5d3d2211e6e1`.

## Table 17 — porównanie bez CPU hostów, 2026-12-20

Na stronie 107 dodano główną tabelę 17: dwa przebiegi każdej wersji
i wynik łączny 311 293 → 2 022 887 pakietów na rzeczywistą sekundę.
Przyspieszenie 6,50× (+549,83%) porównuje optymalizację przed/po,
gdy obie wersje mają scalar CPU 0 ns i rzeczywisty synchroniczny bypass
kolejek i zdarzeń CPU. Nie opisuje samego zysku z wyłączenia CPU.
Nowa seria używa śledzonych b070bf2 i 1c2c38e; brak oryginalnego
lokalnie zmienionego snapshotu historycznego jest jawnie zaznaczony.

Podpis zawiera 50 klientów, 5 backendów, Reno, Go 1.23.2, GOMAXPROCS 32,
dwa świeże procesy na wersję w kolejności before/after/after/before,
około 10 s startup i 10 s warm oraz wspólne adaptacje: 1 TiB oferowanego
payloadu/klienta i krok drivera 2 wirtualne mikrosekundy. Wynik łączny
dzieli sumę pakietów przez sumę zmierzonych czasów QPC. Przypis w 11.1
odsyła do tabeli 17, a podpis tabeli 16 jawnie oznacza historyczny model
CPU włączony z 5 wirtualnymi mikrosekundami/pakiet. Serie są rozdzielone.

Pięć niezależnych review końcowego frozen-v2 oraz final recheck: PASS.
Wcześniejszy dokument odtwarza się dokładnie po cofnięciu tych trzech
bloków. Dane Appendix A/B pozostały bez zmian. PDF ma 149 stron,
bez nowych ostrzeżeń składu i nierozwiązanych odwołań; tabele 16/17
są na stronach 106/107, a link z przypisu na stronie 101 trafia na 107.
Do dodania tabeli nie ponawiano benchmarków ani profilerów, nie zmieniano
runtime. Surowe pomiary są w benchmarks/results/2026-12-20-no-host-optimization/.

Po uzupełnieniu rozdziału wykonano nowe lokalne checki jego 1648 słów,
6 podpisów i przypisu. Cztery treści tabel, liczbowy Appendix B i dziesięć
plików proweniencji benchmarku są zarejestrowane oddzielnie. Wszystkie
uruchomione narzędzia i audyt mają kod 0/PASS. Zastępczy Binoculars CPU
SmolLM2 daje score 1,1172632426023483 i Most likely human-generated;
to niewyskalowana heurystyka, nie oryginalny Falcon ani prawdopodobieństwo.
Osiem chunków bez truncation, pełna rekonstrukcja i audyt tokenizera: PASS.
Największe lokalne pokrycie jednego pliku: 1,042% dla 30 własnych referencji,
0,463% dla 8 plików Go; text-matcher: 1 własny span, 0 zewnętrznych.
To ograniczony korpus, nie sprawdzenie baz prac ani całej literatury.
Oryginalny Binoculars/Fast-DetectGPT pozostają bez modeli; QuillBot
nie uruchomiony po wcześniejszej odmowie wysyłki tekstu. Bez zewnętrznego
uploadu, nowych modeli, retry, commita i push.

Źródło SHA-256:
`2fff3414d48f1f22b2a3865947629ff090477739f1d744871065fb4f5fb736ba`.
PDF SHA-256:
`f6504629d7cae694e168ef6f5c5b4a643a404f391033cc9b58974b2c4f04d014`.
Tekst checków SHA-256:
`2363cdc6ac3282dceb6139c919d775cd5173f0cad4b863a553ecfb26996e6267`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-no-host-table/;
checki: .repo-backups/thesis-detectors/profiling-no-host-table-2026-12-20/.

## Rozdział 12 — ukończony, 2026-12-20

Napisano cały Conclusions and Future Work w zaakceptowanych czterech
podsekcjach: 12.1 Conclusions and Current Limitations, 12.2 Scaling
Experiments and Further Engineering, 12.3 External and Programmable Control
Plane oraz 12.4 Research Directions. Tekst z nagłówkami i podpisami ma
667 słów. Rozdział zajmuje strony 109–112; cały PDF ma 151 stron.

Opisano koordynację wielu niezależnych headless runów z osobnymi kolejkami,
zegarami, stanem i RNG oraz budżetem jednego rdzenia na worker, obejmującym
też runtime/GC i raportowanie. Chaining dotyczy osobnych dokumentów scenariuszy
i przekazywania wyników/parametrów oraz jawnych zasad resetu/przeniesienia
stanu; nie przedstawia obecnych stanów `at` jako brakującej funkcji.
PDES, dalsze liczniki sprzętowe, zewnętrzne RL w Rust przez IPC, własne polityki
i adaptery do Linux/IPVS/własnego balancera pozostają planami. Część badawcza
krótko sygnalizuje koszt i trafność uproszczeń, multi/adaptive fidelity,
koszt uczenia oraz sim-to-real i kalibrację hosta, bez opisu metod i deklaracji
nowości. Wnioski zachowują granice obecnej walidacji transportu.

Dodano dwie własne grafiki wektorowe ze źródłami TikZ:
- Figure 41 na stronie 110: workery 1, 2, …, 16, oddzielne kolejki i zegary
  oraz porównanie czasu tej samej paczki 16 równych zadań. Serialnie 16T,
  idealnie T, założony przypadek 4T/3 ≈ 1,33T daje 12×. Wartość 12× jest
  wyraźnie hipotetyczną ilustracją, nie pomiarem ani prognozą; nie pochodzi
  z wcześniejszych benchmarków ani z oszacowania kosztu cache/GC.
- Figure 42 na stronie 111: konserwatywne oczekiwanie na bezpieczną granicę
  >12 ms po zbuforowaniu zdarzenia 10 ms oraz optymistyczne cofnięcie
  spekulatywnego 12 ms do stanu sprzed 10 ms i wykonanie zdarzeń w kolejności.
  Czas zdarzeń jest wirtualny; kierunek rysunku oznacza realne wykonanie.
  Tekst wymaga cofnięcia skutków zależnych i zaznacza pominięte reguły commit.
  Wykorzystano istniejące pozycje ns3-distributed i jefferson-virtual-time.

Pięć niezależnych pełnych review tego samego frozen-v1 i final recheck: PASS.
Odtworzenie dawnego placeholdera przywraca wcześniejszy plik byte-for-byte;
wcześniejsze rozdziały, bibliografia oraz dane Appendix A/B są bez zmian.
Grafiki i podpisy sprawdzono w docelowym PDF. Brak nowych ostrzeżeń składu
i nierozwiązanych odwołań. Nie zmieniano runtime ani nie wykonywano nowych
testów, pomiarów, benchmarków lub profili. Bez commita i push.

Po całym rozdziale wykonano nowe lokalne checki 667 słów / 4799 znaków,
z dwoma podpisami. Wewnętrzne napisy grafik i liczby ilustracji są
zarejestrowane oddzielnie. Cztery chunki bez truncation, rekonstrukcja tekstu
i audyt tokenizera: PASS. Wszystkie uruchomione narzędzia i audyt mają kod
0/PASS. Zastępczy SmolLM2 Binoculars CPU: score 1,1319715082645416,
etykieta Most likely human-generated; to niewyskalowana heurystyka,
nie oryginalny Falcon ani prawdopodobieństwo autorstwa. CopySpotter:
0 bloków dla 30 własnych referencji; 1 blok dla 8 plików Go, największe
pokrycie jednego pliku 0,582%. Text-matcher: 0 spanów w obu grupach.
Korpus nie obejmuje ogólnej literatury, internetu ani baz uczelnianych.
Oryginalny Binoculars/Fast-DetectGPT pozostają bez modeli; QuillBot
pominięty po wcześniejszej odmowie wysyłki tekstu. Bez uploadu, retry
i pobierania modeli. Nie zmieniano prozy pod wynik detektorów.

Źródło SHA-256:
`f9d5296a69ffdd11c245579990a850dcfd53d3716cc8d7558a3a4d42742d2d73`.
PDF SHA-256:
`e2621a013da5694ba5648c08c4fde8648a2a0ad1f28057bae2d3dd446a5e7bba`.
Tekst checków SHA-256:
`ac2e37b10b45179b963018d23720670be5216f068062992cea99759ddd182860`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-chapter12/;
checki: .repo-backups/thesis-detectors/conclusions-2026-12-20/.

### Drobne poprawki autorskie rozdziału 12 — 2026-12-20

Figure 41: uproszczono nagłówki do Simulator 1, 2, …, 16, usunięto
powtórzone etykiety Simulation, a podpisy słupków opisują wykonanie
sekwencyjne i równoległe. Dane kolejek, zegary, geometria i arytmetyka
16T / T / 4T/3 pozostają bez zmian.

W 12.1 dopisano szersze porównania z ns-3 i podobnymi symulatorami oraz
czasochłonne rozszerzenie istniejącego adaptera transportowego ns-3 do
eksperymentów z load balancingiem. Nie sugeruje to braku obecnego adaptera.

Skupione niezależne review: PASS. PDF: 151 stron, zmieniony tekst wyłącznie
na stronach 109–110; kontrola wizualna i kompilacja bez nowych ostrzeżeń.
Nie powtarzano detektorów dla tej drobnej poprawki autorskiej; wcześniejsze
wyniki dotyczą zapisanej wcześniej wersji. Bez zmian runtime, pomiarów,
commita i push.

Źródło SHA-256:
`09aa9712e9ec8e53dd42aa8d00c1da962e1ecdcefb477c041269aeda3b8824a2`.
PDF SHA-256:
`c906acf269a880b98adfb22b2ba7777afd9a915e0718956e73167f2acc4005de`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-chapter12-copyedits/.

### Figure 41 — puste kafelki symulatorów — 2026-12-20

Po doprecyzowaniu autora usunięto całą zawartość wnętrza kafelków:
kolejki, liczby zdarzeń, zegary, strzałki i opisy pętli. Pozostały tylko
nagłówki Simulator 1, 2, 3, …, 16 i puste pola. Słupki czasu oraz pozostała
treść rozdziału są bez zmian. Skupione review i kontrola wizualna: PASS;
151 stron, zmiana tylko na stronie 110, brak nowych ostrzeżeń kompilacji.
Nie powtarzano detektorów ani benchmarków. Bez commita i push.
PDF SHA-256:
`7237a0ed6340e561a4af6fa5227bb798c20b327c306ab2db4f516741fd6412b8`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-simulator-empty-cards/.

### Figure 41 — charakter szacunku — 2026-12-20

Na prośbę autora przypisek brzmi teraz „Experience-based estimate, not
measured.”. Zachowano założenie równych kosztów przebiegów, definicję T
i wszystkie liczby. Skupione review i kontrola wizualna: PASS; PDF 151
stron, zmiana tylko na stronie 110. Bez nowych pomiarów, detektorów,
commita i push. PDF SHA-256:
`8d9d9b468ab4c4c46cd0883f596ca1a63bb0b8bbba27128ff4cbe515f41dd8e3`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-experience-estimate/.

### 12.1 — przykłady abstrakcji niższych warstw — 2026-12-20

Doprecyzowano „Lower-layer effects” przez przykłady: propagation delay,
bandwidth limits, finite queues, packet loss i ECN marking. Są zgodne
z wcześniejszym opisem modelu. Skupione review i kontrola wizualna: PASS;
151 stron, zmiana tylko na stronie 109, brak nowych ostrzeżeń kompilacji.
Bez nowych pomiarów, detektorów, commita i push. PDF SHA-256:
`42bad69724ac09970b793a819843bbbb66364ab6a40ef9235211363d94f333cc`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-lower-layer-examples/.

### Abstract i uproszczenie Figure 42 — 2026-12-20

Zastąpiono placeholder streszczeniem po angielsku: 166 słów, dwa akapity
na stronie 2. Opisuje cel laboratorium, DES/Go, TCP i zasoby, control plane,
język transpile'owany do JSON, frontend i opcjonalną persystencję PostgreSQL.
Podaje 60 par porównań transportu (20 scenariuszy × trzy algorytmy), zgodne
wyniki zakończenia i postęp danych, z zastrzeżeniem różnic czasowych recovery.
Wyniki wydajności zachowują oddzielne warunki: warm headless bez CPU
0,31 → 2,02 mln pakietów/s oraz historyczne 7,86× dla jednego bezstratnego
transferu NewReno 256 MiB / 100 Mbit/s. Bez twierdzenia o ogólnej przewadze
nad ns-3 lub walidacji fizycznej. Pięć niezależnych pełnych review tej samej
wersji i final recheck: PASS. Nie było potrzebnych poprawek ani nowych pomiarów.

Figure 42 na stronie 111: skrócono nagłówki i etykiety, usunięto numery
rdzeni i powtarzające się notki; zwiększono odstęp paneli (a)/(b) przy tej
samej wielkości grafiki. Zachowano warunek bezpieczeństwa >12 ms przed
wykonaniem 10 i 12 ms oraz cofnięcie stanu sprzed 10 ms w wariancie
optymistycznym. Skupione review grafiki i kontrola wizualna: PASS.

Końcowy PDF ma 151 stron, zmieniły się tylko strony 2 i 111. Źródło
thesis.tex pozostaje identyczne z wersją ocenioną przez pięciu reviewerów;
wcześniejsze rozdziały, bibliografia, keywords i dane załączników są bez
zmian. Kompilacja bez nowych ostrzeżeń. Bez zmian runtime, commita i push.

Po review wykonano jeden ograniczony czasowo przebieg dostępnych lokalnych
kontroli abstractu. Wrapper i wszystkie trzy procesy (similarity,
Binoculars-CPU, tokenizer audit) zakończyły się kodem 0; bez retry,
uploadu, pobierania modeli lub instalowania zależności. Pełne pokrycie
1216 znaków, jeden chunk, 246 tokenów i 245 składników loss; brak truncation.
CopySpotter i text-matcher: 0 bloków/spanów dla 30 własnych referencji
i 8 zainstalowanych plików Go. To ograniczony korpus, nie kontrola całej
literatury, internetu lub baz uczelnianych. Zastępczy SmolLM2 CPU:
score 1,1372549533843994, surowa etykieta Most likely human-generated;
niewyskalowana heurystyka krótkiego tekstu, nie prawdopodobieństwo autorstwa.
Oryginalny Falcon Binoculars/Fast-DetectGPT pozostają bez wymaganych modeli;
QuillBot pominięty po wcześniejszej odmowie wysyłki tekstu, bez ponawiania.
Tekstu nie zmieniano pod wyniki detektorów.

Źródło SHA-256:
`cd2ab5191cb8cc3f4b8291fb13509352c14b18ea5eb86deb3be463f89a2606e7`.
Końcowy PDF SHA-256:
`78900dcf78d8b8fe929bac3c3524223e9e20774b0fb8e28186ada8329a465f2a`.
Surowy input CRLF SHA-256:
`d9bdfa1b62f59c9e914c6cd47e26ca19bf56e67d75eeb4e052335bbf01a79d19`.
Pierwotnie zapisany hash 20bb3f51… oznaczał treść po normalizacji LF;
metadane poprawiono przed scoringiem, bez zmiany zamrożonego tekstu.
Materiały: .repo-backups/thesis-reviews/2026-12-20-abstract/,
.repo-backups/thesis-reviews/2026-12-20-pdes-simplification/,
.repo-backups/thesis-detectors/abstract-2026-12-20/.

### LP przy Figure 42 — 2026-12-20

Doprecyzowano definicję LP (logical process): jedna partycja wspólnego
symulowanego świata, z własnym stanem, kolejką zdarzeń i zegarem wirtualnym,
wymieniająca zdarzenia z pozostałymi partycjami. Zachowano tryb przyszły
opisu planowanego PDES. Skrót rozwinięto także bezpośrednio w podpisie
Figure 42. Grafika i pozostałe wyjaśnienia algorytmów są bez zmian.
Skupione review i kontrola wizualna: PASS; PDF 151 stron, zmienione tylko
strony 110–111, bez nowych ostrzeżeń kompilacji. Abstract jest bez zmian;
nie powtarzano jego checków ani wcześniejszych detektorów rozdziału 12
dla tej drobnej poprawki autorskiej. Bez runtime, commita i push.
Źródło SHA-256:
`064d34b27e17370dfa40f54c69cd6331697c07bf8f0827cc798524459c8302f6`.
PDF SHA-256:
`ee92e023abb6c8a30a8c7b4e34c20a8c63eb0e5cd96d6ba0f6329d09eb6a50fa`.
Materiały: .repo-backups/thesis-reviews/2026-12-20-lp-definition/.

### Audyt formalny całej pracy — 2026-12-20

Na prośbę autora wykonano audyt 151 stron względem przekazanej listy oraz
formularza Z4-PU12 N5 z 01.03.2022, z aktualnie podlinkowanej paczki wydziału.
Nie traktować tego jako potwierdzenia treści nowszego N6; obowiązują też
uzgodnienia z prowadzącym. Trzy równoległe audyty geometrii, typografii
i struktury, synteza oraz końcowa kontrola spójności: PASS jako kontrola
rzetelności raportu, nie stwierdzenie zgodności pracy z każdym punktem.

Sprawdzono wszystkie 42 rysunki i 73 tabele (17 głównych + 56 załącznikowych).
Do poprawy/uzgodnienia: brak polskiego tytułu, streszczenia i keywords na
stronie 2; 14 tytułów tabel głównych 4–17 pod tabelą; widoczna numeracja
2–5 przed końcem Contents; pionowa geometria inna od 25 mm; 34 ilustracje
istotnie wchodzą w margines na oprawę przez centrowanie na całej kartce.
Największe wejście około 4,39 mm na stronie 110. Dwa przypisy (38 i 58)
leżą wysoko pod tekstem. Jest siedem przypisów, nie pięć. Na stronie 2
pozostaje Draft status. To ustalenia audytu, nie zlecone jeszcze poprawki.

Zgodne: A4 pionowo wszystkie strony, poziome marginesy zwykłego tekstu
lustrzane (drobne zaokrąglenia), nominalnie 12 TeX pt, wszystkie 42 podpisy
rysunków pod ilustracjami, 59 tytułów tabel nad tabelami, kompletne
39 cytowanych pozycji bibliograficznych, brak nierozwiązanych odsyłaczy.
Latin Modern wymaga wariantu uzgodnionej czcionki. Interlinia ma 18,85 TeX pt;
nie porównywać bezpośrednio mnożnika LaTeX 1.3 z Wordowym 1.5. Zwykła proza
jest wyjustowana, z lokalnymi wyjątkami listy na 65 i bibliografii 113–117.

Raport dla autora: papers/enginering-thesis/reviews/format-audit-2026-12-20.md.
Dowody i inwentarze: .repo-backups/thesis-reviews/2026-12-20-format-audit/.
Oryginalny thesis.tex/PDF/klasa i pliki dołączane pozostają bez zmian;
źródło 064d34b27e17370dfa40f54c69cd6331697c07bf8f0827cc798524459c8302f6,
PDF ee92e023abb6c8a30a8c7b4e34c20a8c63eb0e5cd96d6ba0f6329d09eb6a50fa.
Nie uruchamiano benchmarków, detektorów ani zmian runtime. Bez commita/push.

### Korekta wszystkich rozbieżności formatowania — 2026-12-20

Na polecenie autora poprawiono cały zakres poprzedniego audytu N5 i jego
listy. Calibri 12 pkt, standardowe `setspace`/`onehalfspacing`, dokładna
geometria 25 mm z dodatkowym 10 mm na oprawę i stopką 13,5 mm od dołu.
`maxdepth=0pt` uwzględnia dolne fragmenty liter w wysokości kolumny;
potwierdzono poprawę na całym PDF bez zmiany nominalnej geometrii.
Rysunki są centrowane w polu tekstu, aby zachować miejsce na oprawę.
Wszystkie 73 tytuły tabel są teraz nad tabelami; 42 podpisy rysunków pod nimi.
Numeracja niewidoczna do końca Contents, siedem przypisów przy dole stron.
Usunięto Draft status. Klasa uczelniana pozostała niezmieniona.

Strona 2 zawiera komplet PL/EN: tytuł, zwięzłe streszczenie i słowa kluczowe.
Pięć niezależnych pełnych review wspólnej końcowej V2 oraz final recheck:
PASS. Nowy tekst zachowuje zakres pomiarów i nie uogólnia przewagi nad ns-3.
Dostępne lokalne kontrole ukończono jeden raz offline dla całych 319 słów
tej strony; zero podobnych bloków w ograniczonym korpusie 30 dokumentów
projektu i 8 plików Go. Wynik zastępczego SmolLM2 nie jest prawdopodobieństwem
autorstwa, zwłaszcza dla krótkiego tekstu dwujęzycznego. Brak uploadu,
ponawiania QuillBot, nowych modeli lub zmian tekstu pod wyniki.

Końcowy PDF ma 144 strony. Pełny walidator: 26/26 PASS, bez przepełnień,
brakujących znaków lub nierozwiązanych odsyłaczy. Nie zmieniono 96 plików
klasy/grafik/listingów/tabel/danych, treści naukowej i wyników rozdziałów.
Pozostają lokalne niekrytyczne komunikaty Underfull, jawne w raporcie.
Zaktualizowano build.ps1 dla Tectonic/XeLaTeX i dodano build.md; natywna
kompilacja sprawdzona, alternatywa WSL oznaczona jako nieprzetestowana.

Raport: papers/enginering-thesis/reviews/format-fixes-2026-12-20.md.
Dowody: .repo-backups/thesis-reviews/2026-12-20-format-fixes/;
kontrole tekstu: .repo-backups/thesis-detectors/front-matter-format-2026-12-20/.
PDF SHA-256 e68b4d99677d653430cee266c586fbc9b6996ace5a2871b9a86051f01fbac104.
Końcowe niezależne review źródeł, walidatora, 14 renderów i kompilacji:
PASS. Dokładnie zweryfikowany PDF i odpowiadające AUX/LOG/TOC/OUT
opublikowano lokalnie w output oraz output/build; zgodność hashy potwierdzona.
Bez nowych pomiarów symulacji, zmian runtime, commita i push.

### Odstępy na stronie streszczeń — 2026-12-20

Na prośbę autora dodano 3 mm przed listami słów kluczowych PL/EN oraz
6 mm między blokami językowymi. Cała treść nadal mieści się na stronie 2.
Kompilacja i niezależna kontrola wizualna: PASS; PDF nadal 144 strony.
Porównanie całego PDF potwierdza niezmienione słowa i układ pozostałych stron.
Zmiana dotyczy wyłącznie odstępów, bez ponawiania detektorów tekstu.
PDF SHA-256 f95c9bae69d93d5bafa2a2df5b0dca3cbeaf21e58769932bf590836ee49b0b68.
Dowody: .repo-backups/thesis-reviews/2026-12-20-frontmatter-spacing/.
Bez commita i push.

### Kolejki przebiegów i niezależne symulatory — 2026-12-22

Doprecyzowanie autora: paczka zawiera wiele przebiegów wykonywanych kolejno
na jednym workerze. Osobno można skonfigurować liczbę niezależnych workerów
/ instancji symulatora. Każdy worker obsługuje własną kolejkę przebiegów;
różne workery mogą działać jednocześnie, ale przebiegi w jednej kolejce
nie wykonują się równocześnie. To kolejka całych symulacji, odrębna od
kolejki zdarzeń DES wewnątrz aktywnego przebiegu. Nadal future work.

Poprawiono 12.2, podpis i rysunek 43 (strona 114): każda kolejka pokazuje
Run 1 → Run 2 → Run 3 → … → Run N, a workery mają oznaczenia 1, 2, 3, …, M.
Numery przebiegów oznaczają lokalne pozycje w kolejce danego workera.
Strzałki pokazują kolejność wykonania,
bez osi czasu i bez deklaracji speedupu. Zachowano budżet jednego rdzenia
na worker. Dwa niezależne przeglądy opisu i grafiki: PASS. PDF ma nadal
161 stron. Bez zmian runtime, nowych benchmarków, commita i push.
