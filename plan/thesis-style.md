# Styl pisania pracy inżynierskiej

Ustalenia z 2026-12-09, na podstawie przekazanej przez autora analizy jego
pytań, szkiców i tekstów technicznych. Stosować podczas planowania,
pisania oraz redakcji pracy.

**Język pracy — ustalenie 2026-12-10:** całą pracę i jej spis treści piszemy
po angielsku. Poniższe polskojęzyczne notatki opisują sposób argumentacji
autora, który zachowujemy w naturalnej angielszczyźnie akademickiej.

## Prowadzenie wywodu

Najważniejszą cechą stylu autora jest przechodzenie od ogólnego stwierdzenia
do konkretnego przypadku i sprawdzanie jego konsekwencji. Czytelnik powinien
rozumieć, co kolejno robi system, dlaczego uzyskuje dany wynik i w jakich
warunkach wyjaśnienie pozostaje prawdziwe.

- Główną myśl lub wynik podawać wcześnie, a następnie uzasadniać je warunkami
  i przebiegiem działania. Pomocniczy porządek: **stanowisko → warunek → kolejne
  kroki → skutek → istotne ograniczenie**.
- Mechanizmy wyjaśniać przez przepływ danych i zmiany stanu. W opisie pakietu
  pokazać jego kolejne etapy oraz to, co każdy etap zmienia.
- Przy przekazywaniu pakietów pisać wprost o obiekcie `Packet`, wskaźniku
  i kopii przy zmianie nagłówka. Nie nazywać tego „stable snapshot”;
  autor uznał ten zwrot za nieintuicyjny (2026-12-20). Słowo snapshot
  pozostaje poprawne w odrębnym kontekście próbek telemetrii.
- Nie zastępować prostego wyjaśnienia skrótowymi frazami typu „Go references
  keep them alive independently of moving FIFO entries”. Nazwać konkretne
  działanie i skutek: kolejka trzyma wskaźnik, więc przesunięcie jej elementu
  nie przesuwa pakietu; kopia przed dodaniem CE nie zmienia innych pakietów
  już będących w sieci. Ustalenie autora z 2026-12-20.
- Przy trudnym pojęciu wprowadzić konkretny przykład, najlepiej liczbowy,
  i przejść przez brakujący krok rozumowania. Definicję umieszczać blisko
  pierwszego użycia terminu.
- Uzasadniać decyzje przez problem, który rozwiązują, oraz ich konsekwencje.
  Gdy wybór ma ograniczenie, pokazać przypadek, w którym staje się ono istotne.
- Łączyć opis z przykładem, pomiarem i wnioskiem tam, gdzie materiał na to
  pozwala. Rozróżniać wynik pomiaru, założenie modelu i hipotezę.

Ten porządek pomaga budować argument. Nie narzuca jednak jednakowego
szablonu każdemu akapitowi ani sekcji.

## Język i rytm

- Pisać naturalną, poprawną angielszczyzną akademicką, z prostymi zdaniami
  i konkretnymi czasownikami. Nazywać wykonawcę działania: nadawcę, silnik,
  kolejkę lub backend.
- Zachować intuicyjność i bezpośredniość autora. Zwięzłość powinna usuwać
  powtórzenia, pozostawiając kroki potrzebne do zrozumienia mechanizmu.
- Rozdzielać długie zdania, jeżeli opisują kilka etapów. Krótsze zdanie może
  zaznaczyć przejście do następnego kroku lub istotny skutek.
- Nadawać niepewności konkretny zakres: wskazywać przyjęte założenie, granicę
  pomiaru albo element wymagający sprawdzenia.
- Zachować ustalone terminy techniczne i nazwy z kodu, gdy pomagają wskazać
  konkretny element. Wyjaśniać je czytelnikowi i stosować konsekwentnie.
- Przy opisie limitów wysyłania podawać konkretnie, ile miejsca pozostało
  i w którym oknie: „1000 B left in cwnd”, „space left in rwnd”. Nie używać
  ogólnego „credit” jako wymyślonej nazwy dodatkowego mechanizmu TCP.
  W DRR wyjaśniać quantum jako porcję „sending allowance” i liczbę bajtów
  pozostałych na daną wizytę. Terminów wymaganych przez standard nie usuwać
  mechanicznie; zdefiniować je i pokazać prosty przykład. Ustalenie autora
  z 2026-12-16: takie konkretne słownictwo stosować także w dalszych sekcjach.
- Każdy fragment powinien być zrozumiały w tekście pracy. Odwołania do
  wcześniejszych ustaleń mają wskazywać pojęcie, rysunek, tabelę lub sekcję.
- Przy timerze nazwać jego cel, zdarzenie rozpoczynające oczekiwanie,
  deadline i możliwość wcześniejszego anulowania. „First pending segment”
  ani „qualifying arrivals” nie zastępują wyjaśnienia, co odbiorca zobaczył.
  Ustalenie autora przy 4.4: późniejsze przyjście nie rozpoczyna kolejnych
  40 ms; drugi segment lub pilna odpowiedź mogą zakończyć czekanie wcześniej.
- Stałe takie jak domyślne 40 ms oddzielać od wymagań RFC. Podać podstawę
  wyboru lub porównywalną referencję implementacyjną z wersją; podobna
  wartość w Linuxie nie dowodzi odtworzenia całej jego polityki.
- Abstrakcje niższych warstw, w tym modelowane oznaczenie ECN i feedback
  TCP, zebrać w osobnej podsekcji rozdziału 4. W 4.4 pozostawić tylko wpływ
  świeżego sygnału ECN na wysłanie ACK. To późniejsza decyzja autora,
  zastępująca rozwinięcie mechaniki IP/ECN przy opisie delayed ACK.
  Nie sugerować, że w tym celu zaimplementowano cały stos IP.

Rozmowne zwroty autora sygnalizują wniosek, zastrzeżenie lub zmianę warunku.
W pracy zachowujemy te funkcje w płynnym wywodzie. Pisownia, interpunkcja
i rozwinięcie skrótów myślowych podlegają redakcji.

## Grafiki, przykłady i kontrola redakcyjna

Grafika lub tabela powinna pomagać zrozumieć mechanizm, porównać warianty
albo ocenić wynik. Tekst ma prowadzić czytelnika przez to, co na niej widać,
i wyjaśniać wynikające z niej konsekwencje. Przykłady hipotetyczne oznaczać
wyraźnie; dane pomiarowe wiązać z ich źródłem i warunkami eksperymentu.

Ustalenie autora z 2026-12-20: nie drukować wewnętrznych plików planowania,
np. `plan/architecture-plan.md`, jako źródeł w podpisach i tekście pracy.
Służą wewnętrznej weryfikacji; dokładne ścieżki zachować w metadanych i audytach.
W tekście jasno rozdzielać historyczne etapy i późniejsze wyniki benchmarków,
z podaniem jednostki pracy. Nie utożsamiać zapisu historycznego z ponownym
potwierdzeniem na podstawie surowego raportu, jeżeli taki raport jest niedostępny.

Przy redakcji sprawdzać, czy fragment ma konkretny sens, wyjaśnia potrzebny
krok i prowadzi do uzasadnionego wniosku. Usuwać puste wprowadzenia,
ogólniki, ozdobniki i powtarzalne formuły. Rozpoznawalność stylu ma wynikać
ze sposobu rozumowania i doboru przykładów.

## Obowiązkowe review każdej nowej sekcji

Ustalenie autora z 2026-12-12: każda nowa sekcja pracy przechodzi
**pięć niezależnych review merytorycznych** przed uznaniem jej za gotową.
Stosować również po istotnej rozbudowie sekcji o nowe twierdzenia.

1. Przygotować wersję roboczą i wskazać jej zakres. Uruchomić pięciu osobnych
   agentów, bez dziedziczenia rozmowy autora tekstu ani wniosków innych
   reviewerów. Każdy otrzymuje tę samą wersję sekcji, kontekst projektu
   i dostęp do potrzebnego kodu oraz materiałów źródłowych.
2. Każdy agent samodzielnie sprawdza całą sekcję: zgodność opisu projektu
   z implementacją, prawdziwość wypowiedzi o innych narzędziach, zgodność
   z dokumentacją i RFC oraz podstawy wyników i porównań. Dokumentację
   zewnętrznych narzędzi sprawdzać w źródłach pierwotnych, z uwzględnieniem
   wersji i różnicy między rdzeniem, rozszerzeniami a kodem badawczym.
3. Przy liczbach sprawdzać raport lub dane źródłowe, workload, jednostki,
   granicę pomiaru, wersję kodu i powtórzenia. Odróżniać pomiar od założenia,
   hipotezy i planu. Brak znalezionego odpowiednika nie dowodzi jego
   nieistnienia. Niepotwierdzonego twierdzenia nie uznawać za sprawdzone.
4. Reviewerzy nie zmieniają tekstu i nie otrzymują nawzajem swoich uwag
   przed zakończeniem niezależnych ocen. Każde znalezisko ma wskazywać
   twierdzenie lub fragment, dowód (URL albo plik i miejsce w kodzie)
   oraz potrzebną korektę lub zakres niepewności.
5. Zebrać wszystkie pięć ocen, połączyć powtórzenia i rozstrzygnąć
   sprzeczności na podstawie dowodów. Poprawić błędy; twierdzenia bez
   podstaw zawęzić, usunąć albo jawnie oznaczyć jako niepotwierdzone.
   Poprawione istotne twierdzenia sprawdzić ponownie przed finalizacją.
6. Po końcowych poprawkach sprawdzić zmieniony tekst w QuillBot AI Detector
   i całym lokalnym zestawie pięciu narzędzi zgodnie z poniższymi procedurami.
7. Skompilować końcowy PDF i sprawdzić tekst, cytowania, odsyłacze i skład.
   Dopiero wtedy przedstawić sekcję autorowi do jego review.

Przebieg: **tekst → 5 niezależnych review → synteza i poprawki →
ponowna kontrola poprawionych twierdzeń → QuillBot i pięć narzędzi lokalnych →
kompilacja i kontrola PDF → review autora**. Nie zastępować pięciu ocen
jedną oceną z pięciu perspektyw.

Spis treści został uzgodniony. Od 2026-12-12 powstaje tekst pracy, zaczynając
od „Context and Problem” w Introduction. Stosować te zasady do pisania
i kolejnych redakcji, zachowując rozróżnienie gotowych fragmentów i planów.

### Dodatkowe wymagania Architecture — 2026-12-13

Aktualizacja autora z 2026-12-13: podczas pisania Architecture **nie
uruchamiać pięciu reviewerów po pojedynczych zmianach**. Do cyklu pięciu
niezależnych ocen wrócić po ukończeniu sekcji Architecture. Każdy reviewer
otrzymuje tę samą zapisaną wersję i kontekst rozdziału; ocenia zgodność
z kodem, czytelność przepływu i spójność opisu. Oceny mogą odbywać się
falami przy ograniczeniu liczby równoczesnych agentów, z zachowaniem
ich niezależności. Bieżąca kompilacja i kontrola PDF pozostają bez zmian.

Wyjątek z kolejnego polecenia autora: podsekcja 2.2 „Experiment Model and
Forwarding Modes” ma przejść **pięć niezależnych review już teraz**, wraz
z kontrolą nowych ilustracji. Detektory AI i narzędzia podobieństwa nadal
pozostają odłożone; nie uruchamiać ich w ramach tego etapu.

Aktualizacja autora z 2026-12-13: w trakcie pisania Architecture **nie
uruchamiać detektorów po pojedynczych zmianach**. QuillBot i cały lokalny
zestaw pięciu narzędzi uruchomić dopiero po ukończeniu rozdziału, dla
**całego końcowego tekstu wraz z podpisami**. To zastępuje w tym rozdziale
wcześniejszą zasadę skanowania każdego zmienianego fragmentu. Review
merytoryczne, poza opisanym wyjątkiem podsekcji 2.2, także odłożono do
ukończenia sekcji; PDF sprawdzać na bieżąco.
Rozszerzyć jawny korpus podobieństw o źródła Architecture; zachować raporty,
wersje i pokrycie tokenów. Wyniki nadal nie rozstrzygają autorstwa ani plagiatu.

Grafiki mają mieć jakość publikacyjną: własny układ dopasowany do wyjaśnienia,
wyraźną hierarchię i przepływ, spójną typografię oraz wektorowy eksport.
Punktem odniesienia jest czytelność *Attention Is All You Need*. Sprawdzać
każdy rysunek w docelowej skali skompilowanego PDF, także w szarości.
Zakres podsekcji, osobne zadania ilustracji i etapy pracy opisuje
[plan Architecture](thesis-outline.md#plan-opracowania-architecture--ustalenia-2026-12-13).

## Kontrola w publicznym detektorze AI

**Ustalenie autora z 2026-12-15 dla rozdziału 4:** podsekcja 4.1
„TCP Overview and Packet Journey” ma około 300–400 słów i własną ilustrację.
Po napisaniu wykonać pięć niezależnych review tej samej wersji tekstu,
podpisu i grafiki, syntezę, poprawki oraz kontrolę końcowego PDF.
QuillBot oraz lokalny zestaw pięciu narzędzi pozostają odłożone do
ukończenia całego rozdziału „Network and TCP Model”; wtedy objąć kontrolą
cały końcowy tekst wraz z podpisami. Nie uruchamiać ich po samej 4.1.

**Podsekcja 4.2 — ustalenie autora z 2026-12-15:** celować w 500–600 słów
tekstu głównego i dwie tabele. FIFO, DRR i WFQ wyjaśnić intuicyjnie,
na wspólnym przykładzie, z grafikami tam, gdzie pomagają zrozumieć przepływ.
Wykonać pięć niezależnych pełnych review tej samej wersji tekstu, tabel,
podpisów i ilustracji; po poprawkach ponownie sprawdzić zmienione miejsca
i końcowy PDF. Detektory nadal dopiero po całym rozdziale 4.

**Doprecyzowanie 4.2 z 2026-12-16:** najpierw wyjaśnić role `Input`
(czekające pakiety), `Ingress` (koordynacja) i `Link` (czas odbioru).
Dodać osobny schemat modelowanego NIC jako złożenia niezależnych RX/TX;
nie utożsamiać go z pojedynczą kolejką ani pełną implementacją sprzętu.
Przed tabelą 1 krótko wprowadzić profile `shared` i `separate` oraz składnię
ich wyboru. Późniejsze użycia NIC mają odsyłać do zdefiniowanego modelu.
Po zmianie pięć niezależnych pełnych review wspólnej zapisanej wersji 4.2,
poprawki i kontrola PDF, bez detektorów AI/podobieństwa przed końcem rozdziału.

**Podsekcja 4.3 — zaakceptowany zakres:** handshake, ręczny MSS,
różnica rwnd/cwnd, Window Scaling, sender SWS avoidance i zamykanie.
Dwa przykłady wektorowe: zestawianie/zamykanie oraz kredyt obu okien.
Wyraźnie odróżnić profil modelu od wymagań RFC i ilustrację od pomiaru.
Pięć niezależnych pełnych review tej samej zamrożonej wersji tekstu,
podpisów i grafik; po poprawkach sprawdzić zmienione twierdzenia oraz PDF.
Kontrole AI/podobieństwa dopiero po całym rozdziale 4; nie uruchamiać
ich po samej 4.3. Bez zmian logiki symulatora ani commita tej podsekcji.

**Podsekcja 4.4 — ustalenie autora z 2026-12-16:** około 400 słów
po angielsku o odbiorze zakresów bajtów, ACK kumulacyjnym, domyślnych
natychmiastowych ACK i opcjonalnym delayed ACK. Dwa czytelne przykłady:
przyjście danych poza kolejnością oraz moment wysłania ACK przy progu
dwóch segmentów i timerze 40 ms. Wyjaśnić koszt oczekiwania przy oknie
jednego MSS. Nie mylić chwili obsługi TCP z chwilą odebrania ACK przez
nadawcę; grafiki są przykładami, nie wynikami pomiaru. Pięć niezależnych
pełnych review wspólnej wersji, poprawki i kontrola PDF. Bez zmian logiki,
commita oraz detektorów AI/podobieństwa przed ukończeniem rozdziału 4.

**Nowsze ustalenie autora z 2026-12-16 — skrócenie istniejących 4.1–4.4:**
wcześniejsze limity słów opisują pierwsze wersje, nie docelową objętość.
Standardowe mechanizmy streścić i wskazać konkretne sekcje pierwotnych RFC
lub publikacji. Usunąć powtórne obliczenia oraz narrację odtwarzającą
krok po kroku to, co już pokazuje grafika. Zachować osiem ilustracji,
dwie tabele, warunki przykładów oraz własne reguły, parametry i ograniczenia
modelu. Przeprowadzić pięć niezależnych pełnych review tej samej zamrożonej
wersji całych 4.1–4.4, poprawki i końcową kontrolę PDF. Nie dopisywać nowych
podsekcji ani zmieniać runtime. Detektory nadal dopiero po całym rozdziale 4.

**Podsekcja 4.5 — zaakceptowany plan:** 250–300 słów po angielsku,
jeden wzór z precyzyjnym odsyłaczem do RFC 6298 oraz jedna czytelna
ilustracja timera DATA. Wyraźnie oddzielić estymację RTT od backoffu,
nasze ustawienia i reset po postępie ACK od zaleceń RFC oraz timer
retransmisji od timeoutu bezczynności. Pięć nowych niezależnych pełnych
review wspólnej zamrożonej wersji, poprawki i końcowa kontrola PDF;
AI/podobieństwa dopiero po całym rozdziale 4. Bez zmian runtime i commita.
Rozdział 5 o modelu hosta ma być znacznie krótszy niż rozdział 4.

**Podsekcja 4.6 — ustalenie autora z 2026-12-16:** zaplanować i napisać
po angielsku, w objętości podobnej do 4.5, około 300 słów. Zakres:
Loss Detection and Recovery, jeden wspólny przykład kilku braków,
oddzielne role wykrywania straty, SACK, PRR i polityki congestion control.
Pięć niezależnych pełnych review wspólnej wersji tekstu, grafiki, podpisu
i źródeł; po poprawkach sprawdzić zmienione miejsca i końcowy PDF.
Bez zmian runtime w ramach tej podsekcji; detektory dopiero po całym
rozdziale 4. Oddzielna zatwierdzona zmiana default minimum RTO na 1 s
ma własne minimalne testy i review kodu.

**Najnowsza korekta autora z 2026-12-15:** podsekcja 3.5 ma mieć około
300 słów i przejść pięć niezależnych review, syntezę uwag, poprawki,
ponowną weryfikację poprawionych twierdzeń i końcową kontrolę PDF.
Nie uruchamiać teraz detektorów AI ani podobieństwa. Wcześniejsze zlecenie
kontroli po samej 3.5 zostało wycofane. Kontrole całego końcowego rozdziału
DES (3.1–3.6 wraz z podpisami) wykonać po ukończeniu 3.6, ostatniej
planowanej podsekcji, i po jej pięciu niezależnych review oraz poprawkach.
Zestaw pozostaje ten sam: QuillBot, Binoculars, Binoculars-CPU,
Fast-DetectGPT, CopySpotter i text-matcher. Zapisać zakres, SHA-256,
wersje narzędzi, surowe wyniki i ograniczenia zgodnie z poniższą procedurą.

**Aktualizacja autora z 2026-12-14 dla rozdziału 3:** podsekcja 3.1
„Discrete Events and Virtual Time” przechodzi pięć niezależnych review
tekstu, ilustracji i źródeł. Na tym etapie nie uruchamiać detektorów AI
ani narzędzi podobieństwa. Te kontrole pozostają odłożone do ukończenia
całego rozdziału o silniku DES. Bieżące poprawki, kompilacja i kontrola
końcowego PDF pozostają częścią pracy nad podsekcją.

Zlecenie podsekcji 3.2 z tego samego dnia utrzymuje ten przebieg: około
400 słów po angielsku, własna grafika wizualizująca problem prototypu,
pięć niezależnych review, uwzględnienie uwag autora o odstępach i czytelności
rysunku oraz końcowa kontrola PDF. Detektory nadal odłożone do końca rozdziału.

Podsekcja 3.3 zachowuje ten sam przebieg: angielski opis wykonania zdarzeń,
krótki pseudokod i przykład kolejki przed/po jednym kroku. Pięć niezależnych
review obejmuje tę samą zapisaną wersję tekstu, grafiki i kod silnika;
po syntezie uwag następują poprawki i kontrola PDF. Detektorów nie uruchamiać
przed ukończeniem całego rozdziału DES.

Podsekcja 3.4: około 500 słów po angielsku, dwupanelowa grafika z kopcem,
slotami i naprawą korzenia, pięć niezależnych review tej samej wersji
tekstu, obrazu i źródeł. Sprawdzić również cytowanie metody Floyda.
Kompilacja i kontrola PDF pozostają wymagane; detektory nadal odłożone.

Ustalenie autora z 2026-12-12: po każdej zmianie tekstu pracy sprawdzić
zmieniony fragment w publicznym detektorze AI. Skan ma obejmować wersję
po końcowych poprawkach; każda dalsza zmiana tekstu wymaga ponownego skanu.
Ta kontrola uzupełnia pięć niezależnych review merytorycznych.

Skan udostępnia niepubliczny tekst zewnętrznemu dostawcy. Korzystać z usługi
objętej wyraźną zgodą autora na przesyłanie zmienianych fragmentów pracy;
zachować tę zgodę na kolejne redakcje w uzgodnionym zakresie.

**Zgoda autora z 2026-12-12:** autor wyraźnie zezwolił na przesyłanie
zmienianych fragmentów pracy do QuillBot AI Detector w celu skanowania
i raportowania wyników, począwszy od obecnego Introduction (420 słów,
bez przypisu i bibliografii). Zgoda obejmuje także przyszłe zmieniane
fragmenty pracy w tej samej usłudze i pozostaje ważna; nie pytać o nią
ponownie w tym zakresie. Nie obejmuje płatnych skanów, zmiany dostawcy
ani redakcji w celu omijania detekcji.

W raporcie podać usługę, datę, zakres przesłanego tekstu, surowy wynik
z etykietą i skalą dostawcy oraz wyjaśnienie, co oznacza. Można zachować
lokalny artefakt wyniku i skrót sprawdzonego tekstu. Gdy usługa jest
niedostępna, wymaga logowania albo zatrzymuje skan limitem lub CAPTCHA,
zapisać „nie wykonano” z powodem. Nie wymyślać wyniku ani nie obchodzić
logowania, limitów lub CAPTCHA.

Wynik jest omylną obserwacją pomocniczą, nie rozstrzyga autorstwa ani plagiatu
i nie zastępuje weryfikacji merytorycznej. Nie ustalać automatycznego progu
akceptacji ani nie redagować tekstu w celu omijania detekcji.

## Lokalny zestaw pięciu narzędzi

Ustalenie autora z 2026-12-12: wykonać teraz, a następnie po każdej zmianie
tekstu pracy pełny zestaw kontroli na końcowej wersji zmienionego tekstu:

- Binoculars — oryginalny projekt ahans30;
- Binoculars-CPU — wariant weberBen;
- Fast-DetectGPT;
- CopySpotter;
- text-matcher.

Zestaw uzupełnia QuillBot i pięć niezależnych review merytorycznych.
Bieżące polecenie autora upoważnia do obecnych i kolejnych lokalnych kontroli
w tym zakresie; nie pytać ponownie o tę samą zgodę. Kod i modele pobierać
lokalnie, a obliczenia prowadzić lokalnie, bez przesyłania tekstu pracy
do usług inferencji. Pobranie modelu nie oznacza przesłania tekstu pracy.

Dla każdego przebiegu zachować datę, zakres i SHA-256 tekstu wejściowego,
rewizje narzędzi i zależności oraz identyfikatory i rewizje modeli. Zapisać
polecenia, konfigurację, surowe wyniki i etykiety, skalę oraz zastosowany
próg interpretacji narzędzia; nie traktować go jako progu akceptacji pracy.
Podać liczbę tokenów wejścia i faktycznie ocenionych, podział na fragmenty
oraz każde obcięcie tekstu. Wskazać ścieżki wejścia, logów i raportów.
Artefakty przechowywać lokalnie w `.repo-backups/thesis-detectors/`,
rozdzielając wersje tekstu według daty i skrótu wejścia; bieżący raport:
`.repo-backups/thesis-detectors/introduction-2026-12-12.md` i `.json`.

CopySpotter i text-matcher porównują tekst z jawnie określonym korpusem
referencyjnym. Manifest korpusu ma zawierać źródłowe URL-e i skróty plików;
raport musi wskazywać wykorzystaną wersję manifestu. Nie przedstawiać tego
porównania jako przeszukania całej sieci ani uczelnianych baz. Dopasowanie
może wynikać z poprawnego cytatu, bibliografii lub terminologii: wymaga
sprawdzenia kontekstu i nie stanowi samo w sobie werdyktu o plagiacie.

Wariant Binoculars-CPU nie jest niezależnym głosem wobec Binoculars.
Nie uśredniać różnych metryk ani nie zamieniać ich w zbiorczy werdykt
o autorstwie. Wyniki służą raportowaniu ograniczonych obserwacji,
bez redakcji w celu omijania detekcji. Każda dalsza zmiana tekstu wymaga
ponownego uruchomienia całego zestawu. Brak modelu, zależności, zasobów
lub inna rzeczywista przeszkoda oznacza „nie wykonano” dla danego narzędzia
z konkretnym powodem i logiem; brak wyniku nigdy nie oznacza wyniku zero.

Wariant zgodności sprzętowej lub zależności jest dopuszczalny wyłącznie
z jawnym opisem różnicy: nie oznaczać go jako ukończonego przebiegu
domyślnego. Pierwszy lokalny Fast-DetectGPT (2026-12-12) wykonano w BF16
zamiast FP16, po przerwaniu zbyt wolnej próby FP16 na CPU. Binoculars-CPU
ma zachowane wyniki dla obu sprawdzonych wersji Transformers. Kolejne
kontrole powinny zachować te same ustawienia albo wyraźnie wskazać zmianę.
Przed ponownym uruchomieniem zachować wejście i małe dowody poprzedniej
wersji w katalogu daty i skrótu SHA-256; nie nadpisywać historii wyników.
