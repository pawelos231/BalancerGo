# Plan przebudowy load balancera

## Cel

Rozwinąć własny symulator balancera L4 z czasem wirtualnym, wiarygodnym modelem
transportu i zasobów oraz możliwością porównywania wyników i kosztu uproszczeń.
Projekt ma realizować wymagania pracy inżynierskiej i stanowić bazę do
późniejszych eksperymentów naukowych.

## Pisanie pracy inżynierskiej — ustalenia 2026-12-08

- Rozpoczynamy przygotowanie tekstowej części pracy w istniejącym szablonie LaTeX.
- **Język pracy — 2026-12-10: angielski**, również tytuły rozdziałów i spis
  treści. Angielski szkielet 12 rozdziałów zapisano w
  `papers/enginering-thesis/output/thesis.tex` i skompilowano do `thesis.pdf`.
- Orientacyjna objętość: **około 70 stron**, do doprecyzowania przy planowaniu rozdziałów.
- Priorytetem jest bardzo wysoka jakość merytoryczna i redakcyjna: intuicyjne
  wyjaśnienia, przejrzysta narracja oraz czytelne, spójne grafiki i tabele.
  Punktem odniesienia dla czytelności prezentacji jest *Attention Is All You Need*.
- **Styl autora — ustalenia 2026-12-09:** zachowujemy jego sposób rozumowania:
  konkretne stanowisko, warunki, przebieg działania, przykład i wynikające
  konsekwencje. Tekst ma być naturalny, intuicyjny i precyzyjny.
  Szczegółowe zasady pisania i redakcji: [styl pracy](thesis-style.md).
- **Review tekstu — ustalenie 2026-12-12:** każda nowa sekcja oraz istotne
  rozszerzenie o nowe twierdzenia wymaga pięciu niezależnych review przed
  finalizacją. Reviewerzy sprawdzają fakty względem kodu, źródeł pierwotnych,
  wersji narzędzi i raportów pomiarowych, bez znajomości wzajemnych ocen.
  Następnie synteza, poprawki, ponowna kontrola istotnych twierdzeń oraz
  kompilacja i sprawdzenie PDF. Dokładny przebieg: [styl pracy](thesis-style.md#obowiązkowe-review-każdej-nowej-sekcji).
- **Objętość Introduction — ustalenie 2026-12-12:** cały wstęp ma mieć
  około 400–500 słów, łącznie z podsekcją o rezultacie i organizacji pracy.
  Aktualny szkic obejmuje cztery podsekcje i około 470 słów z nagłówkami
  oraz przypisem; warunki benchmarku zachowano w sekcji 1.4.
- **Kontrola detektorem AI — ustalenie 2026-12-12:** po każdej zmianie
  tekstu pracy sprawdzać końcową wersję zmienionego fragmentu publicznym
  detektorem i raportować usługę, zakres oraz jej wynik. Zachować pięć
  review merytorycznych; wynik detektora jest dodatkową obserwacją.
  Szczegóły: [zasady kontroli](thesis-style.md#kontrola-w-publicznym-detektorze-ai).
- **Lokalny zestaw kontroli tekstu — ustalenie 2026-12-12:** autor zlecił
  uruchamianie Binoculars, Binoculars-CPU i Fast-DetectGPT oraz Copy Spotter
  i text-matcher także po kolejnych zmianach tekstu, obok QuillBota.
  Zachowywać surowe wyniki, wersje modeli, limit i pokrycie tokenów oraz
  jawny korpus porównawczy dla podobieństw. Nie uśredniać różnych skal
  i nie przedstawiać ograniczonego korpusu jako przeszukania internetu.
  Artefakty obecnego sprawdzenia: `.repo-backups/thesis-detectors/`.
- **Architecture — ustalenie 2026-12-13:** przed pisaniem dopracować kolejność
  podsekcji i plan własnych grafik o jakości publikacyjnej, z czytelnością
  inspirowaną *Attention Is All You Need*. Każda figura wyjaśnia konkretną
  zależność; zachować spójną typografię, wektorowe źródła i kontrolę w PDF.
  Po każdej mniejszej zmianie tekstu, grafiki lub podpisu wykonać pięć
  niezależnych review. Po zamknięciu rozdziału sprawdzić cały jego tekst
  wraz z podpisami w QuillBot i pięciu narzędziach lokalnych, z jawnym
  korpusem źródeł Architecture. Dotychczasowe kontrole fragmentów pozostają.
  Szczegóły: [plan rozdziału](thesis-outline.md#plan-opracowania-architecture--ustalenia-2026-12-13).
  Na tym etapie zapisujemy wymagania; nie tworzymy jeszcze tekstu ani grafik.
- **Uproszczenie opisu wykonania — 2026-12-13:** w Architecture przedstawiać
  główny model jako sekwencyjną pracę na jednym rdzeniu w danej chwili,
  bez rozwijania mapowania G:M:N. Jedna gorutyna właściciela świata może
  przemieszczać się między rdzeniami; komunikacja, zapis i runtime mogą
  działać równolegle. Uproszczenie nie oznacza przypięcia do rdzenia ani
  jednordzeniowości całej aplikacji. Wirtualne rdzenie hostów są osobnymi
  zasobami modelu realizowanymi zdarzeniami DES.
- **Kolejność rozdziałów uzgodniona — 2026-12-10:** obowiązuje lista 12 części
  w [planie pracy](thesis-outline.md). Następny krok to doprecyzowanie
  podrozdziałów. Proponowany budżet to 66 stron rozdziałów wraz z grafikami
  i tabelami, około 70–80 stron ze stronami wstępnymi i bibliografią;
  objętość pozostaje szacunkiem do sprawdzenia w szablonie LaTeX.
- **Planowanie spisu treści — 2026-12-09:** rozpoczęto zbieranie tematów w
  [roboczym spisie treści](thesis-outline.md). Pierwszy blok wyjaśni wybór
  DES, oddzielenie czasu modelu od harmonogramu Go oraz kontrolę przebiegu
  i tempa wykonania eksperymentu.
- Szkic obejmuje również osobny blok o modelu sieci i TCP: algorytmy
  kontroli przeciążenia, abstrakcje niższych warstw, ingress oraz polityki
  TX FIFO/DRR/WFQ. Końcowa część zarysuje badania i Future Work:
  PDES, wiele niezależnych przebiegów i zewnętrzny control plane RL w Rust/IPC.
- **Uzupełnienia zakresu — 2026-12-10:** osobne bloki obejmą load balancer,
  algorytmy wyboru backendów i aktualizację wag przez control plane, język
  scenariuszy i etapy transpilacji do JSON oraz krótszy opis frontendu,
  kontraktu `fixed`/`states` i komunikacji HTTP/WebSocket. Zaplanować porównania
  algorytmów na tych samych wejściach w kilku rodzinach obciążeń.
- Część realizacyjną otworzy krótki opis architektury i uruchomienia usług
  przez Docker Compose. Zapis rezultatów wyjaśni osobny blok: selekcja metryk,
  ograniczony bufor, worker w gorutynie, zapis partiami do PostgreSQL,
  przeciążenie i powody oddzielenia operacji SQL od wykonania modelu.
- **Profilowanie i optymalizacje — ustalenie 2026-12-10:** osobny blok pracy
  przedstawi wybrane zmiany z rejestru E9, flamegraphy CPU przed/po oraz wpływ
  redukcji alokacji na GC i szybkość wykonania. Przytoczyć zmierzone około 8×
  względem ns-3 z warunkami i wersjami konkretnego porównania. Korzyść dla
  eksperymentów L4 powiązać z kosztem wykonania serii workloadów i zachowaniem
  poprawności modelu; pomiar prostego transportu ma własny zakres odniesienia.
- **Architektura i pokrycie funkcji — 2026-12-10:** rozwinąć opis X klientów,
  jednego LB i Y backendów, granic odpowiedzialności oraz przyczyn takiego
  podziału. Pokazać osobno NAT, DSR i IPIP tunnel, w tym bezpośrednie odpowiedzi
  TCP w dwóch ostatnich trybach. W szkicu uwzględnić również model CPU hosta,
  kontrolowaną losowość oraz ruch SYN-only i mechanizmy ochronne backendów.
  Bloki robocze mogą stać się podrozdziałami; nie wymagają osobnego rozdziału
  każdy przy docelowej objętości około 70 stron.
- **Podział modeli — 2026-12-10:** model hosta otrzymuje osobną sekcję.
  Model gotowości/dostępności backendów i kontrolowana losowość są osobnymi
  podsekcjami architektury na początku pracy. Health checks opisujemy pod
  modelem sieci: droga sond, współdzielone zasoby, interwały i timeouty.
  Podsekcja gotowości wyjaśnia stany i dopuszczenie do ruchu, a control plane
  wykorzystanie dostarczonych obserwacji, bez powtarzania transmisji sond.

**Zmiana zakresu — 2026-11-19:** bieżące założenia pracy inżynierskiej obejmują
wyłącznie model TCP. UDP nie jest obecnym wymaganiem ani warunkiem ukończenia
projektu; pozostaje odłożonym rozszerzeniem bez terminu realizacji (sekcja 1.7).

**Zakres doprecyzowany — 2026-10-25:** symulator bada balancer warstwy 4,
w kierunku IPVS. Modelujemy ruch, połączenia TCP, forwarding,
zasoby sieci i hostów oraz control plane. Nie planujemy modelu aplikacji:
żądań HTTP, operacji biznesowych, pracowników backendu ani retry/resume operacji.
Payload jest strumieniem bajtów bez semantyki aplikacyjnej.
Nieudany transfer kończy się wynikiem niepowodzenia i pomiarem częściowo
dostarczonych danych; nie wznawiamy go automatycznie na innym backendzie.

**Zakres aktualny — 2026-10-29:** skupiamy się na własnym symulatorze,
jego walidacji i eksperymentach. Wspólny kontrakt dla różnych balancerów,
adapter naszego symulatora, własny balancer na rzeczywistych socketach
i adapter IPVS przenosimy poza bieżącą listę commitów do
[Future](#future-adaptery-i-inne-load-balancery).

Obowiązującą kolejność implementacji i jej status określa wyłącznie
[aktualny plan commitów](#aktualny-plan-commitów--obowiązujący-2026-10-31).
Opisy modeli niżej określają docelowe zachowanie, a historyczny plan topologii
dokumentuje wykonane prace. Nie są alternatywnymi listami kolejnych zadań.

Aktualizacja — 2026-10-19: minimalna migracja istniejącej ścieżki TCP na czas
wirtualny i jawne łącza została zaimplementowana (sekcja 1.11).
Dokładniejszy TCP, nowe scenariusze ataków, mechanizmy
obronne rozwijamy po tej migracji. Wspólny kontrakt i adaptery są odłożone
zgodnie z aktualnym zakresem opisanym wyżej.
Kod migracji oczekuje na szczegółowy przegląd użytkownika.

## Aktualny plan commitów — obowiązujący 2026-10-31

To lista uzgodniona po review kierunku badawczego. Wspólny kontrakt,
adaptery i implementacje innych balancerów są odłożone do Future.
W razie zmiany priorytetów aktualizujemy
numerację i status tutaj, a w opisach modeli pozostawiamy odsyłacze.

**Bieżąca kolejność — 2026-11-19:** po uzgodnionym zakresie E5 realizujemy
E6 — więcej algorytmów wyboru backendu, a następnie E7 — sieciowe health checks,
automatyczne sterowanie, ataki i ochronę. E8 dodaje pełną obsługę p95/p99
z wykresami, diagnostykę ograniczeń, porównywanie serii eksperymentów,
PostgreSQL i asynchroniczny zapis rezultatów. E9 obejmuje benchmarki,
profilowanie i optymalizacje wersji sekwencyjnej.
Wstępny zakres tych epików jest rozpisany niżej; podział na commity
doprecyzujemy przed implementacją.
**Zmiana zakresu — 2026-12-01:** równoległość przenosimy do
[Future Work](#future-work-równoległość-i-komunikacja-między-procesami).
Dotyczy to PDES, workerów obliczeniowych, kolejek lock-free, równoległych
niezależnych symulacji oraz grupowania predykcji i shared memory dla RL.
Nie należą do bieżącego E9 i nie mają teraz terminu ani commitów wykonawczych.
**Zakres badawczy — 2026-12-01:** modele Low/Medium, agregacja segmentów lub
przepływów oraz adaptive fidelity przenosimy do
[badawczego Future Work](#future-work-modele-low-i-medium-oraz-adaptive-fidelity).
Nie są bieżącymi optymalizacjami E9 ani warunkiem ukończenia zakresu inżynierskiego.
Obejmuje to także dawny baseline przepływowy (43) i porównanie tych modeli (45).
**Uzgodnienie kolejności — 2026-11-19:** E6 wykonujemy w całości przed E7.
Benchmarki regresji, celowane profilowanie wydajności i optymalizacje pozostają
w końcowym E9; nie dodajemy wcześniejszego etapu optymalizacji w E5–E8.
Testy poprawności powstają przy każdej funkcji. Pomiary czasu i obciążenia
modelowanej sieci w E7/E8 służą eksperymentom, a nie optymalizacji kodu symulatora.

Dotychczasowe numery 25–50 pozostają identyfikatorami zakresów, nie odrębną
listą kolejności: 26–34 należą do E6, 25 i 37–41 do E7, a 46–47 do E9.
Dawne numery 48–50 zachowujemy wyłącznie jako historię odłożonego bloku PDES.
E9 następuje po E8 i zastępuje wcześniejsze odłożenie optymalizacji do czasu
walidacji istniejącego modelu (42 i 44). Testy poprawności i porównanie z referencyjnym DES
pozostają warunkiem wdrożenia zmian; porównania z ns-3/IPVS są osobnym etapem.
Historycznie BBR (35) i politykę kolejki (36) wydzielono po E6/E7.
Oba rozszerzenia są już wdrożone; ich aktualny status podaje blok poniżej.
Porównania z ns-3 i Linux/IPVS pozostają odłożoną walidacją naukową.

**Rozszerzenie uzgodnione — 2026-12-03:** do bieżącego zakresu przed walidacją
z ns-3 (42) dodajemy TCP Window Scaling, opcjonalne PRR oraz jawne profile
interfejsów i współdzielenia zasobów LB. Window Scaling rozpoczyna rozszerzenia
TCP po ujednoliceniu dziedziczenia `queue`; PRR wdrażamy jako osobne rozszerzenie.
Profile interfejsów doprecyzowujemy wraz z planowanymi trybami forwardingu; są niezależne
od wyboru NAT/DSR/tunelowania.
BBR (35), polityka kolejki oparta na czasie (36) i TX per przepływ z DRR pozostają
w uzgodnionym zakresie; aktualizacja 2026-12-05 dodaje osobny commit WFQ po DRR.
Nowe pozycje mają identyfikatory TCP-WS, TCP-PRR i LB-NIC,
żeby nie zmieniać historycznych numerów. Wdrożono je w bloku 2026-12-05.

**Implementation status — 2026-12-05:** stages 1–8 are integrated through
`f6c4470`. Stage 9's agent reviews, regression checks and documentation audit
cover the implemented mechanisms; the user's final manual code review is still
pending. Historical scope IDs 35, 36, 42 and 44 remain unchanged.

| Stage | Implemented scope | Integrated commit |
| --- | --- | --- |
| 1 | Network queue inheritance, explicit-zero handling and default 1024 | `956f42e` |
| 2 | Optional RFC 7323 Window Scaling, default off and peer-decline fallback | `cc6a3cd` |
| 3 | Optional RFC 9937 PRR, with classic recovery retained | `ad17406` |
| 4 | BBRv1 model pinned to Linux v4.19, delivery estimates and virtual pacing | `7e4956f` |
| 5 | Sojourn-threshold AQM using actual virtual queue wait | `cbc6a72` |
| 6 | Per-flow/direction TX queues and fixed-quantum DRR; FIFO remains default | `ffda603` |
| 7 | Equal-weight WFQ with reference-service accounting | `daf3043` |
| 8a | NAT, DSR and IPIP tunnel paths with actual return bypass | `c8d9eaa` |
| 8b | Shared/default or separate full-duplex client/backend NIC resources | `f6c4470` |
| 9 | Agent correctness/quality/final reviews, combined regression tests and documentation audit; user review pending | Completed in the final integration commit |

Every mechanism has native JSON and language configuration, validation,
reporting, documentation and focused tests. Omitted settings retain the existing
NAT/shared/FIFO/classic-recovery profile with Window Scaling off. Default-run
comparisons retain all 42 frozen cases and 37,721,259 events; build metadata and
wall time are excluded, and the added effective FIFO policy metadata is asserted
separately. These checks establish regression parity, not fidelity to a real stack.

**Final engineering checks — 2026-12-05:** complete Go tests, `go vet`, generated
command-contract synchronization, TypeScript, all 1099 frontend tests, ESLint and
the production build passed. The PostgreSQL-dependent integration path was not
exercised because no database was available. Browser checks covered Planned and
Live DSR with separate NICs and WFQ, the direct-return path, interface rates and
guide clicks opening the real LB inspector. The illustrative view adds no model
resources or counters (`66032f3`, `4567667`).

The 36-case native composition test combines Reno/PRR/ECN or BBRv1/classic,
scaled windows, SACK, delayed ACK, CPU processing and sojourn queues with all
three forwarding modes, both NIC profiles and all three TX policies. Each case
confirms eight 32 KiB transfers. The BBR cases allow 120 virtual seconds because
Not-ECT AQM drops require loss recovery; client and established-mapping idle
cleanup are disabled for this acceptance check. A separate 18-case CLI matrix
also completed all eight transfers per case. These short CLI cases can be below
the wall-clock resolution and are correctness checks, not packet-rate benchmarks.
The final field-layout audit reduces `Output` from 296 to 288 B on amd64;
`Packet` remains 48 B. The benchmark reader now supports separate RX ledgers
without adding mirrored NIC TX/branch drops twice.

**TCP timeout-recovery correction — 2026-12-05:** the later saturated-TX
comparison exposed a missing TCP repair path. An isolated 16 KiB stream could
confirm only 10 KiB in 15 s after one-time original losses, even when every retry
arrived. Each missing segment waited for another backed-off RTO. The correction
adds a separate old-data replay cursor and current repair-flight budget. Advancing
ACKs can release further pending repairs within cwnd/rwnd before new source data.
Fresh SACK skips buffered bytes; a new RTO distrusts those reports and restarts
repair. Highest-sent sequence, cumulative payload ownership, fast-recovery guard,
Karn/backoff and BBR pacing remain intact. No scenario field or switch was added.

Correctness review, code-quality review and final independent review completed.
All Go tests, `go vet` and the ten language-documentation tests passed. Regression
coverage includes supported CC/SACK modes, consecutive tail loss, loss of a retry,
fresh SACK and reneging, unsent tail data sharing cwnd, zero/reopened rwnd,
synchronous partial ACKs and BBR pacing. Eight older public-client tests now
explicitly account for ACK-clocked repairs while retaining their timer, RTT,
threshold, sequence, transfer-progress and outcome assertions.

The 42 frozen scenarios all finish: 37 remain exactly identical after excluding
build identity and real wall time. Five existing timeout/retransmission cases
change intentionally: TCP loss/SACK/ECN/delayed CUBIC, CPU availability, bursty
loss, timeline burst/recovery and the health-check return link. For example,
bursty-loss completion rises from 0 to 4, and timeline recovery from 23 to 24.
The earlier parity and performance tables above/below remain historical evidence
for their recorded pre-correction binary, not a new equivalence claim.

The original 18 TX comparison inputs were rerun byte-for-byte unchanged. Each
run lasts 15 virtual seconds: eight persistent 64 MiB streams and 100 short
16 KiB streams arriving every 20 ms from 1 s; two identical backends; 20 Mbit/s
shared NAT forwarding budget and otherwise 1 Gbit/s links. Reno/SACK uses scaled
1 MiB rwnd and initial cwnd 64 MSS. CPU service, random loss, ECN and AQM are
disabled; tail-drop capacity is per directed output. Idle cleanup is disabled,
and hold-open retains every short transfer for report extraction.

| Slots/output | TX policy | Confirmed MB/s | Short completion | Short p95 | Output drops |
| --- | --- | ---: | ---: | ---: | ---: |
| 256 | FIFO | 2.324 | 100/100 | 470 ms | 71 |
| 256 | DRR | 2.357 | 100/100 | 1135 ms | 973 |
| 256 | WFQ | 2.340 | 100/100 | 673 ms | 842 |
| 1024 | FIFO | 2.271 | 100/100 | 578 ms | 0 |
| 1024 | DRR | 2.337 | 100/100 | 3073 ms | 3747 |
| 1024 | WFQ | 2.354 | 100/100 | 1520 ms | 2836 |

Rates use confirmed unique payload per virtual second. All policies consume
almost 20 Mbit/s of wire service. Seeds 1–3 reproduce identical model outcomes;
they do not provide independent statistical observations. FIFO still gives lower
short-transfer p95 here; DRR/WFQ have more equal bulk progress, but their fair
selection does not change shared tail-drop admission. More drops and different
ACK feedback therefore remain relevant after repairing TCP. This synthetic
experiment establishes neither general policy rankings nor scientific accuracy.
Raw before/after inputs, reports, regression results and binary identities are in
[the local comparison archive](../.repo-backups/tx-policy-comparison-2026-12-05/),
with final measurements in `after-rto-final/`.

**Short default-profile performance check — 2026-12-05:** Windows 10 Home,
AMD Ryzen 9 9950X3D (32 logical CPUs), Go 1.23.2, `GOAMD64=v1`, `GOGC=100`.
Each binary ran sequentially with one warmup and three measured repetitions per
case. Rates below are total LB forwarding starts divided by total model wall
time, including data, ACK, control and retry packets. They are packets per real
second; input parsing, world setup and JSON output are outside this model clock.
No browser, recorder, database, profiler or modeled CPU service ran here.

| GOMAXPROCS | Workload | Before packets/s | After packets/s | Change |
| --- | --- | ---: | ---: | ---: |
| 2 | 50 clients / 5 backends, throughput fixture | 1,664,215 | 1,647,391 | −1.0% |
| 2 | 500 clients / 50 backends, same fast links | 1,761,037 | 1,649,731 | −6.3% |
| 2 | 500 clients / 50 backends, realistic links, 1% access loss | 640,282 | 650,727 | +1.6% |
| 32 | 50 clients / 5 backends, throughput fixture | 1,813,255 | 1,657,703 | −8.6% |
| 32 | 500 clients / 50 backends, same fast links | 1,815,993 | 1,679,288 | −7.5% |
| 32 | 500 clients / 50 backends, realistic links, 1% access loss | 670,714 | 652,703 | −2.7% |

The before binary includes stage 1's queue-default fix, which cannot change these
explicitly configured queues. Both versions use NAT/shared/FIFO, classic Reno,
unscaled 65535-byte receive windows and adaptive RTO; new optional mechanisms
are disabled. This measures the default-path cost of the extension, not the
relative benefit of enabled BBR, PRR or fair queuing. Every measured case is
deterministic and its complete virtual result matches before/after after removing
wall time and separately asserting the new effective FIFO metadata. Three
repetitions do not establish statistical significance; retain the observed
slowdowns as regression evidence rather than claiming a performance improvement.

Raw inputs, reports, binary/build identities and all measurements remain in the
ignored local [execution archive](../.repo-backups/transport-queue-block-2026-12-05/).
`perf-before-p2`, `perf-before-p32`, `perf-reviewed-p2`, `perf-reviewed-p32` and
`final-performance-summary.json` are the final comparison. Earlier `perf-after-*`
directories precede the last layout cleanup and are retained as intermediate
evidence. The final default parity report is `invariant-reviewed/summary.json`.

Current references: [TCP profiles](../visualizer/docs/language/tcp.md),
[network queues](../visualizer/docs/language/queues.md),
[TX scheduling](../visualizer/docs/language/tx-scheduling.md), and
[forwarding/interface profiles](../visualizer/docs/language/shared-lb-limits.md).

**Etap 10 odłożony — decyzja wykonawcza 2026-12-05:** walidacja TCP z ns-3
(42) i kalibracja Linux/IPVS (44) przechodzą do późniejszej pracy naukowej.
Nie należą do obecnego wykonania etapów 1–9 i nie blokują domknięcia tego bloku.
Testy poprawności oraz lokalne przebiegi porównawcze nadal są obowiązkowe.

**Illustrative topology task — implemented 2026-12-05:** Live and Planned
aggregation guides add no modeled resources. The base is `66032f3`; final UI
integration supports direct TCP return and separate NIC summaries. Browser checks
cover Planned/Live DSR, separate interfaces and WFQ; guide selection opens the
real LB. This adds no stage number or change to packet delivery.

Ta numeracja określa bieżącą kolejność etapów, a nie numery historycznych
commitów. PDES, RL przez IPC, adaptery oraz modele Low/Medium pozostają
w Future Work.

**Konfiguracja PRR i polityk TX w języku — aktualizacja 2026-12-05:**
mechanizmy otrzymują opcjonalną, jawną deklarację na poziomie ustawień całego runu.
PRR należy do istniejącego górnego bloku `tcp`. Wybór polityki TX grupujemy
z przepustowością w bloku `egress` wewnątrz `balancer`, bez osobnego bloku `tx`.
Pole przepustowości nazywamy `link`, tak jak w istniejącym bloku `ingress`.
W pierwszej wersji wybór recovery i schedulera pozostaje stały podczas runu;
przepustowość egress nadal może zmieniać się na osi czasu.
Implemented syntax:

```text
tcp {
    SACK true
    recovery prr
}

balancer lb {
    ingress 1GB
    egress {
        link 1GB
        policy drr
    }
}
```

- Brak `tcp.recovery` oznacza `classic`: dotychczasową procedurę recovery
  wybranego algorytmu CC i profilu TCP/SACK, bez PRR. Nie wymusza Reno,
  nie włącza fast recovery w Tahoe/none ani wyłączonego fast retransmit.
- Brak `egress.policy` oznacza `fifo`: obecne FIFO każdego
  wyjścia LB i wybór najstarszego gotowego heada przez wspólny dispatcher.
  To zachowanie nie jest ścisłym globalnym FIFO wszystkich oczekujących pakietów.
- `egress.policy` ma wartości `fifo`, `drr`, `wfq`; `default` jest aliasem FIFO.
  Nazwy polityk zapisujemy małymi literami. WFQ wdrożono osobno po DRR.
  Raport zapisuje rozstrzygniętą politykę, np. `fifo`, zamiast samego aliasu.
- Zachować skrót `egress 1GB`: ustawia przepustowość z domyślną polityką FIFO.
  Blok `egress { link 1GB }` ma to samo znaczenie. Skrótu i bloku nie wolno
  deklarować jednocześnie dla tego samego ustawienia.
- Blok z samą polityką, np. `egress { policy drr }`, zachowuje domyślną
  przepustowość wynikającą z `defaults.link`; jawne `egress.link` ją nadpisuje.
- `egress.link` nadal ustawia wspólny budżet forwardingu LB. Nowa składnia
  nie dodaje fizycznego łącza, serializacji ani dodatkowej kolejki.
- `egress.policy` steruje tylko wysyłaniem pakietów przez LB. Pozostaje niezależne
  od `balancer.algo`, wyboru backendu, algorytmu CC i kolejek CPU.
- Nieznana polityka lub niewspierana kombinacja ustawień powoduje błąd
  walidacji przed Start. Domyślne wartości stosujemy przy pominięciu pola,
  bez cichego zastępowania błędnej konfiguracji innym mechanizmem.
- W commitach implementujących poszczególne mechanizmy dodać dokumentację języka
  z tabelą jawnych wartości domyślnych, przykładem z deklaracją i bez niej,
  macierzą zgodności oraz nazwą rzeczywiście użytej polityki w raporcie.
  Normalizacja natywnego JSON i kompilacja języka mają dawać te same defaults.

The implemented PRR profile is `prr-rfc9937`. DRR grants 1500-byte quanta;
WFQ uses nonpreemptive finish labels with every TX weight fixed at 1. The shared
profile has one scheduling domain. Separate NICs have one domain each, with
round-robin opportunities for the single global grant. This is not a promise of
equal end-to-end throughput or byte fairness between NICs. Unequal TX weights,
client priorities and full FQ-CoDel remain outside the implemented profile.

**Dokumentacja katalogów backendu — wymaganie refaktoru, 2026-12-03:**
każdy utrzymywany katalog backendu w `simulator/` ma otrzymać krótkie `docs.md`
po angielsku. Dotyczy to także katalogów grupujących pakiety, podpakietów,
komend, testów, fixtures i migracji. Katalogi wygenerowanych wyników, binarek,
cache oraz archiwalne kopie kodu nie są częścią tego zakresu.

- Kilkoma prostymi zdaniami wyjaśnić, po co istnieje katalog i jaką część
  przepływu obsługuje. Używać konkretnego przykładu, jeśli ułatwia zrozumienie.
- Wymienić najważniejsze pliki lub podkatalogi oraz ich rolę; nie kopiować
  pełnego spisu funkcji ani komentarzy z kodu. Dodać krótkie odnośniki do
  sąsiednich etapów przepływu, gdy są potrzebne do nawigacji.
- Odróżnić konfigurację wejściową, rozwiązane ustawienia, plan wykonania,
  stan runtime i dane wyjściowe tam, gdzie dany katalog ich dotyczy.
- Dokumentować rzeczywistą zawartość po przenosinach. Nie nazywać wspólnych
  pakietów raportowania warstwą wyłącznie frontendową ani `internal` synonimem
  komunikacji z frontendem. Aktualizować dokumentację przy kolejnych zmianach.
- Utworzenie lub przeniesienie katalogu obejmuje jego `docs.md` i poprawienie
  odsyłaczy. Sprawdzenie kompletności i zgodności opisów z kodem jest częścią
  końcowego review refaktoru; dokumenty mają pozostać krótkie i intuicyjne.

Status oznacza wdrożenie zakresu, nie gwarancję kompletnej walidacji modelu.
Uzgodnienie wykonawcze 2026-11-09: dokończyć Epic 1 sekwencyjnie do E1.16,
z osobnym commitem Git po każdym etapie. Każdy etap zachowuje pełny przebieg:
implementacja i testy → niezależny code review → poprawki → code-quality review
→ poprawki → końcowy niezależny review → poprawki i końcowe sprawdzenia → commit.
Autor wykona później zbiorczy przegląd. Nie czekamy na osobną zgodę między etapami.
**Zakresy 1–22, P0.1–P0.4 oraz E1.1–E1.16 są wdrożone lokalnie. Epic 1 jest zakończony.
Epic 2 jest zakończony: E2.1–E2.3 (`04ff69c`, `e77bbce`, `f033651`).
E3.1–E3.9 są wdrożone. Epic 4 zakończony: E4.1–E4.30 wdrożono, osobno
reviewowano, commitowano i wypchnięto na main. Epic 5 rozpoczęto od E5.1.1
(składnia rozkładu jednostajnego); E5.0.1 (wspólny kontrakt), E5.0.2 (izolacja RNG)
i E5.1.2 (backendowe samplery uniform) są wdrożone. E5.1.3 domyka kompilację
i walidację nazwanych definicji, E5.1.4 dodaje dokumentację i podgląd gęstości.
E5.1–E5.14 są zakończone. E5.15 — losowy koszt CPU — wdrożono lokalnie
2026-11-16, do dokładnego review autora. E5.16–E5.27 wdrożono 2026-11-19.
Zakres E5.15–E5.27 zapisano następnie w 13 osobnych commitach, od `05d3388`
do `7ff1d6d`, bez pushowania. E5.28 pozostaje odłożony. E6.1–E6.12 są wdrożone;
E6.13 domknięto 2026-11-23 i zapisano w commicie `0e5d7be`.
Następny zakres to E7.**
Przygotowanie P0 poprzedza epiki.

**Uproszczenie frontendu — 2026-11-11:** konfigurację edytujemy wyłącznie jako
pełny dokument JSON (`fixed` i wszystkie `states`), z jawnym Apply JSON / Discard
JSON edits, ścisłą walidacją lokalną i autorytatywną walidacją backendu. Usunięto
ręczne akordeony Experiment/TCP/CPU/łączy/zasobów, mutatory formularza i operacje
Add/Copy/Move/Delete stanów. Import/eksport i biblioteka presetów korzystają z tego
samego zastosowanego dokumentu; pozostaje jeden Start i dotychczasowe sterowanie
Stop. Niezastosowany JSON blokuje akcje korzystające z draftu do zastosowania lub
odrzucenia edycji. Planned topology zachowuje slider po zadeklarowanych timestampach
oraz inspektory zasobów i łączy. Kontrakty backendu i semantyka symulatora pozostają
bez zmian. Opisy formularza i ręcznej edycji stanów w wykonanych E2 oraz historycznych
wpisach poniżej dokumentują poprzedni interfejs i zostały zastąpione tym zakresem.
Epic 4 połączył źródło języka z JSON przez jawne tryby JSON/Language,
bez przywracania formularza. Backend nadal przyjmuje wyłącznie native JSON v2.

Zakresy 23–24 oraz uzgodnione rozszerzenia UI, Results i języka konfiguracji
rozwinięto w blok P0 → E1 → E2 → E3 → E4; E5 rozszerza go o profile losowe.
Dalszą kolejność wyznaczają E6–E9 opisane poniżej.
Oznaczenia P0.1, E1.1 itd. określają konkretne,
osobno reviewowane commity najbliższego bloku; 23–24 pozostają oznaczeniami
jego podstawy kontraktu i wykonania. Po 17 wydzielono protokoły.
Po 19 dodano ręczne MSS jako
dodatkowy zakres bez zmiany numeracji. Po trzecim zakresie
wykonano dodatkowo refaktor odpowiedzialności opisany niżej. Nie zmienia on
numeracji; runnery z commitów 4–5 wdrożono jako kolejne zakresy.
Po zakresie 13 wydzielono algorytmy CC do osobnego pakietu
`client/congestion_control`; późniejszy refaktor po 17 przenosi go do
`protocols/tcp/congestion_control`. Żaden z tych refaktorów nie zmienia numeracji.

**Historia planu — 2026-11-08; kolejność zastąpiona ustaleniem 2026-11-19:**
po BBR (35) i polityce kolejki (36)
dodajemy odłożony blok SYN flood i ochrony (37–41). Nie rozpoczynamy go teraz;
najbliższym zakresem pozostaje konfiguracja zmienna w czasie (podstawa 23–24).
Przygotowanie P0 i szczegółowy podział modernizacji na commity E1–E5 opisuje
rozpiska poniżej.
Health checks pozostają w 25. Walidacja TCP ma teraz numer 42, baseline
przepływowy 43, kalibracja IPVS 44, a porównanie modeli 45. Zakresy 43 i 45
odłożono 2026-12-01 do badawczego Future Work. Końcowe audyty,
review autora i poprawki wykonujemy po bloku ochrony (41), przed walidacją (42).

**Rozszerzenie — 2026-11-10:** po języku konfiguracji i transpilatorze (E4)
planujemy Epic 5: opcjonalne profile losowe ruchu, kosztów hosta i warunków sieci.
Każdy rozkład ma cztery osobne commity; wspólne podstawy kontraktu i RNG
poprzedzają ich implementację oraz integrację parametrów. Po podziale
z 2026-11-15 E5.25–E5.28 pozostają kandydatami warunkowymi do doprecyzowania.
W chwili dodania E5 następne było E2.1; obecny status określa akapit powyżej.
Dodanie E5 nie zmienia numeracji 25–50 ani nie oznacza rozpoczęcia jego
implementacji. Podział E5 jest wstępny.

**Historia podziału z 2026-11-04; zakresy 48–50 odłożono 2026-12-01 do Future Work:** polityka kolejki oparta na czasie
oczekiwania pozostaje w 36. W ówczesnym planie po porównaniu modeli (45) następowały profilowanie
i benchmarki komponentów (46), optymalizacje sekwencyjne (47), przygotowanie
pod PDES (48), prototyp konserwatywnego PDES (49) i porównanie DES/PDES (50).
To historyczny podział, nie bieżące zobowiązanie E9. Porównanie modeli (45)
jest badawczym Future Work, a kolejki lock-free również pozostają odłożone.

**Zmiana kolejności — 2026-11-03:** rozdzielenie klienta i TCP wykonano teraz,
po SACK (17), przed ECN (18), jako dodatkowy zakres. `client` zachowuje generator
obciążenia, a `server` zachowuje rolę hosta backendu. Wspólne `protocols/tcp`
przejmuje nadawcę, odbiorcę, stany połączeń, bufory, timery i recovery;
podpakiety `congestion_control` i `sack` zawierają ich wyspecjalizowane mechanizmy.
`protocols/udp` pozostaje miejscem na przyszły protokół, bez implementacji UDP.
Przed ns-3 nadal obowiązuje audyt granic po dalszych rozszerzeniach oraz dokładne
review autora, poprawki i testy; nie odkładamy ponownie całego podziału kodu.

**Podział TCP — 2026-11-10, commit `8f24d66`:** `protocols/tcp/sender` przejmuje nadawanie danych,
obsługę ACK, bufor wysyłania, RTT/RTO, ECN nadawcy i recovery. `protocols/tcp/receiver`
przejmuje przyjmowanie połączeń, bufor odbioru, rwnd, ACK/delayed ACK i ECN odbiorcy.
Klient i backend importują odpowiedni podpakiet bez fasady w korzeniu `tcp`.
Korzeń pozostaje miejscem wyłącznie na faktycznie wspólny kod, jeśli będzie potrzebny;
obecne PayloadSource, estymator RTO i konstruktor pakietów należą do nadawcy.
`congestion_control` i `sack` zachowują dotychczasowe lokalizacje. Pakiety endpointów
nie importują się wzajemnie. Prywatne testy idą z implementacją; wymiana endpointów
jest sprawdzana przez publiczne API w `tcp/tests/behavior/integration`.
Walidacja podziału: wszystkie 22 pliki produkcyjne są identyczne po pominięciu
deklaracji pakietu; zachowano 49 testów i 68 funkcji testowych/pomocniczych.
Pełne testy Go, `go vet`, build i gofmt przechodzą. Przeglądy poprawności
i jakości oraz końcowy niezależny review nie wskazały problemów. Refaktor zapisano i zsynchronizowano z main.

**Podział congestion control — 2026-11-10, commit `7ee935e`:** każdy wariant ma osobny pakiet
`congestion-control/{reno,newreno,tahoe,cubic,none}`. Korzeń zachowuje Policy,
typy zdarzeń/odpowiedzi i wspólne okno ClassicWindow z dotychczasową arytmetyką.
`factory` waliduje konfigurację i wybiera wariant; wspólny kod nie importuje
implementacji, a algorytmy nie importują fabryki ani siebie wzajemnie.
TCP sender używa factory.NewWithMSS. Prywatne testy CUBIC/NewReno idą z kodem,
a przekrojowe testy MSS, limitów, ECN i SACK korzystają z fabryki.
Zmiana ma zachować matematykę, timery, recovery oraz walidację konfiguracji.
Walidacja podziału: zachowano 28 testów i 9 helperów. Porównanie po normalizacji
nazw pakietów i eksportowanych symboli potwierdza identyczność ciał algorytmów,
wspólnego okna, polityki none i kolejności walidacji. Pełne testy Go, vet, build
i gofmt przechodzą. Review poprawności, jakości i końcowy niezależny review nie wskazały problemów; commit zsynchronizowano z main.

Walidacja refaktoru: pełne testy Go, `go vet` i build oraz porównanie 24 pełnych
raportów scenariuszy z binarką sprzed zmian. Po pominięciu rzeczywistego czasu
wykonania raporty są identyczne, łącznie ze zdarzeniami, pakietami i stanami TCP.
Osobny test uruchamia nadawcę i odbiornik TCP bez pakietów klienta i backendu.
Wykonano code review, poprawki, code quality review i końcowe code review;
regresje obejmują zatrzymanie odbiornika i podmianę połączenia w callbackach.

**Zmiana kolejności — 2026-11-01:** po fast retransmit/recovery (11),
wymiennym interfejsie CC i Tahoe (12) oraz CUBIC (13) dodajemy NewReno (14).
Następnie domykamy FIN/RST (15) i niezależny lifecycle (16), dodajemy SACK (17),
ECN (18) oraz delayed ACK (19). Zasoby, zdarzenia i algorytmy LB mają numery 20–34.
BBR pozostaje odłożony do punktu 35. Po nim dodajemy politykę kolejki (36)
oraz blok SYN flood i ochrony (37–41), a przed walidacją TCP względem ns-3 (42)
sprawdzimy granice klienta i TCP, wykonamy review autora oraz uzupełnienie testów.
Porównania historycznie oznaczano numerami 42–45; zakresy 43 i 45 są obecnie
w badawczym Future Work. Celem jest wiarygodny, wersjonowany profil TCP,
a następnie badanie wpływu usuwania poszczególnych mechanizmów na wyniki
i koszt symulacji.

**Rozszerzenie algorytmów LB — 2026-10-29:** w kodzie istnieją Round Robin
i Random. WRR jest punktem 26; pozostałe uzgodnione algorytmy dodajemy
w punktach 27–34. Kontrakty adapterów i inne implementacje balancerów
pozostają w Future.

Pomiary i uruchamianie eksperymentów:

- [x] **1. Scenariusze referencyjne** — powtarzalna macierz konfiguracji RTT,
  powrotu ACK i rozmiarów transferów.
- [x] **2. Unikalny payload** — osobne liczniki bajtów odebranych przez backend
  i potwierdzonych klientowi, również dla nieukończonych transferów.
- [x] **3. Wyniki transferów** — sukcesy, błędy, transfery w toku, czasy
  i sumaryczne retransmisje.
- [x] **4. Runner JSON z CLI** — uruchamianie pełnego scenariusza oraz zapis
  informacji potrzebnych do odtworzenia przebiegu.
- [x] **5. Runner wielu powtórzeń** — wykonywanie serii eksperymentów
  dla różnych seedów.

Domknięcie ograniczonego modelu TCP:

- [x] **6. Bajtowe SEQ/ACK** — zastąpienie numeracji segmentów numeracją bajtów.
- [x] **7. Bufor odbiorczy i rwnd** — buforowanie danych, kumulacyjne ACK
  i reklamowane okno.
- [x] **8. Okno nadawcze** — wiele niepotwierdzonych segmentów jednocześnie.
- [x] **9. RTT i adaptacyjne RTO** — pomiar RTT, estymacja SRTT/RTTVAR,
  Karn, niezależnie wybieralny backoff oraz konfiguracja idle timeoutów.
- [x] **10. Podstawowy Reno** — cwnd, slow start, congestion avoidance
  i reakcja na timeout.
- [x] **11. Fast retransmit i recovery** — wykrywanie strat przez duplikaty ACK
  i odzyskiwanie transferu.

Wymienne algorytmy kontroli przeciążenia, bezpośrednio po fast retransmit/recovery:

- [x] **12. Wymienne algorytmy kontroli przeciążenia** — wybieralny Reno
  i historyczny Tahoe, wspólny interfejs uwzględniający okno oraz pacing.
- [x] **13. CUBIC** — osobny algorytm oparty na określonym profilu RFC 9438.
- [x] **14. NewReno** — osobny wariant Reno według RFC 6582: częściowy ACK
  w fast recovery wywołuje retransmisję kolejnego brakującego segmentu,
  bez przedwczesnego kończenia recovery; obsługa wielu strat w jednym oknie bez SACK.

Domknięcie stanu połączeń i pozostałe mechanizmy TCP:

- [x] **15. Zamykanie TCP** — FIN, RST, stany i timery zamykania.
- [x] **16. Niezależny lifecycle** — klient, backend i LB samodzielnie utrzymują
  oraz zwalniają swój stan. Usunąć bezpośrednie zatrzymywanie klientów przez
  `RemoveServer()`; usunięcie backendu nie kończy zdalnych klientów przez callback.
- [x] **17. SACK** — negocjacja, bloki odebranych zakresów i selektywne
  odzyskiwanie strat po stronie nadawcy.
- [x] **Dodatkowy refaktor po 17: protokoły** — transport TCP poza klientem
  i hostem backendu, podpakiety `tcp/congestion_control` i `tcp/sack` oraz
  generator obciążenia wywoływany przez mały interfejs źródła danych.
- [x] **18. Klasyczne ECN** — negocjacja, jawna polityka oznaczania przeciążenia
  w kolejce oraz pełna ścieżka ECT/CE → ECE → reakcja nadawcy/CWR.
- [x] **19. Delayed ACK** — opcjonalne ACK po dwóch nowych segmentach albo
  po timerze wirtualnym; konfiguracja, liczniki, preset i testy integracji.
  Opcjonalny limit maksymalnego `cwnd` pozwala badać stałe okno 1/2 MSS,
  niezależnie od dużego `rwnd`. BBR dołączamy później.
- [x] **Dodatkowy zakres po 19: ręczne MSS** — wspólne `tcp.mssBytes`,
  domyślnie 1024 B, bez wymiany opcji w handshake. Wartość ustawiamy w JSON;
  dawny formularz oferował 536/1024/1452/1460/8960 B lub własną wartość. Segmentacja, wszystkie CC,
  ECN i SACK korzystają z wybranego MSS. Jednostka obciążenia pozostaje
  równa 1024 B; całkowity payload jest niezależny od segmentacji.

Każdy zakres zawiera konfigurację profilu, scenariusze poprawności i zapis
efektywnych ustawień w raporcie. Przełączniki oraz ich zależności projektujemy
przy wdrażaniu każdego mechanizmu. Zakresy planu mają różną wielkość; szczególnie
BBR wymaga doprecyzowania oraz podziału
na mniejsze, reviewowalne zmiany przed ich realizacją.
Wczesne porównania algorytmów używają tych samych dostępnych mechanizmów TCP;
SACK i ECN dołączamy jako osobne rozszerzenia profili. Przed commitem 35
ustalamy konkretną wersję BBR i jej wymagania. Pełna walidacja awarii, przeciążeń
i ataków nadal wymaga niezależnego lifecycle z commita 16.

Zasoby i zachowanie własnego balancera:

- [x] **20. Model hosta** — wirtualne rdzenie, skończona kolejka
  i koszt obsługi pakietu.
- [x] **21. Zasoby LB** — podłączenie modelu hosta do przetwarzania
  pakietów balancera.
- [x] **22. Zasoby backendów** — niezależna konfiguracja przetwarzania
  transportu każdego backendu.
- [ ] **23. Kontrakt konfiguracji czasowej** — `fixed` i mapa `states`,
  pełne konfiguracje zasobów/obciążenia oraz walidacja harmonogramu przed Start.
- [ ] **24. Wykonywanie przygotowanych przejść** — atomowe zmiany limitów,
  dostępności i dopływu klientów, wyliczone przed Start. Szczegółowe commity
  tej podstawy i rozszerzeń UI są rozpisane poniżej jako E1–E4; E5 dodaje
  uzgodnione opcjonalne profile losowe po ukończeniu E4.

Poniższe numery zachowują znaczenie zakresów: 26–34 realizujemy w E6,
a 25 oraz 37–41 w E7. Kolejność implementacji określają epiki.

- [ ] **25. Sieciowe health checks** — proby przechodzące przez modelowane
  łącza i zasoby, z konfigurowalnym interwałem, timeoutem oraz progami
  kolejnych sukcesów i porażek.
- [x] **26. Weighted Round Robin** — ważony wybór nowych połączeń oraz wagi
  backendów w konfiguracji, normalizacji, UI i raporcie.
- [x] **27. Least Connections (LC)** — wybór backendu z najmniejszym
  obciążeniem liczonym połączeniami według jawnego profilu liczników LB.
- [x] **28. Weighted Least Connections (WLC)** — liczba połączeń względem
  wagi backendu, z tymi samymi zasadami liczenia co w LC.
- [x] **29. Power of Two Choices (P2C)** — losowanie dwóch kandydatów
  i wybór mniej obciążonego na podstawie liczby połączeń.
- [x] **30. Source/Flow Hashing** — kontekst nowego połączenia w wyborze
  backendu oraz deterministyczny hash źródłowego IP albo 5-tuple.
- [x] **31. Consistent Hashing** — pierścień ze stabilnymi ID i węzłami
  wirtualnymi, ograniczający zmiany przypisań po zmianie zbioru backendów.
- [x] **32. Maglev** — osobny wariant stabilnego haszowania z tablicą
  wyboru backendu i jawnym rozmiarem tej tablicy.
- [x] **33. Shortest Expected Delay (SED)** — wybór minimum
  `(liczba połączeń + 1) / waga wydajności`.
- [x] **34. Never Queue (NQ)** — preferowanie backendu bez połączeń,
  a przy braku takiego kandydata wybór przez SED.

Parametry, zasady liczników i zależności tych algorytmów opisuje sekcja 1.9.
Round Robin i Random zachowujemy jako wdrożone punkty odniesienia.

Pozostałe mechanizmy TCP i kolejek:

- [x] **Etap 1. Dziedziczenie `defaults.queue` przez ingress LB** — ujednolicić
  pojemność oczekujących kolejek sieciowych: każda kierunkowa kolejka endpointu
  oraz każda FIFO wejściowa LB korzysta z `defaults.queue`, jeśli nie ma własnego
  jawnego ustawienia. W ingress LB oznacza to tę samą odziedziczoną pojemność
  osobno dla FIFO klientów i FIFO backendów, przy wspólnym limicie przepustowości.
  - Pierwszeństwo: jawne `ingress.queue` → `defaults.queue` → wbudowane `1024`.
    Zachować jawne `queue 0`; pominięcie pola nie może być utożsamiane z zerem.
  - Uzgodnić kompilację języka i normalizację natywnego JSON/CLI tak, żeby
    niejawnie wstawione `1024` nie maskowało dziedziczenia. Istniejące jawne
    ustawienia scenariusza mają nadal pierwszeństwo, również na osi czasu.
    Informację o pominięciu pola zachować od dekodowania konfiguracji;
    nie odgadywać jej na podstawie wartości konkretnego `LinkConfig`.
  - Zmiana dotyczy pojemności `queue`; nie rozszerza automatycznie dziedziczenia
    pozostałych właściwości ingress. Kolejki CPU pozostają pod `host.queue`.
  - Zaktualizować dokumentację defaults, kolejek i wspólnego ingress LB oraz
    przykłady, które opisują dotychczasowy wyjątek. Dodać testy: brak ustawień
    daje `1024`, `defaults.queue 256` daje ingressowi `256`, lokalne `64` wygrywa,
    jawne `0` w defaults i ingress zostaje zachowane, a obie FIFO ingress
    i kolejki CPU mają właściwy zakres. Dostosować istniejące testy wymuszające
    niezależny default pojemności ingress, zachowując testy odrębności pozostałych
    pól. Sprawdzić zgodność język → JSON → backend i bezpośredniego JSON/CLI.
  - Wdrożono 2026-12-05. Dekoder zachowuje obecność pola przed normalizacją;
    jawne zero pozostaje zerem. Przykłady z jawnym wcześniejszym limitem mają
    teraz ten sam limit również w źródle języka. Trzy niezależne przeglądy
    bez uwag; pełne testy Go, 1071 testów frontendu, TypeScript i vet przechodzą.
    Porównanie 42 istniejących przebiegów (37 721 259 zdarzeń) nie wykazało zmian
    wyników poza wyłączonymi z porównania metadanymi build i czasem rzeczywistym.

- [x] **TCP-WS. Window Scaling** — optional SYN-only negotiation, separate
  directional shifts 0–14 and unscaled SYN windows. Both peers must offer it;
  otherwise the connection uses an unscaled window. Internal buffers support up
  to 1,073,725,440 bytes without storing payload contents. SYN cookies retain
  the negotiated options. Scaling defaults off; persist probes and an application
  that stops reading remain outside the profile.
- [x] **TCP-PRR. Proportional Rate Reduction** — optional RFC 9937 sections
  6.1–6.4, with a conservative SafeACK check. Reno/NewReno/CUBIC require SACK
  and fast retransmit; BBR/Tahoe/none reject PRR. Peer-declined SACK falls back
  to the selected CC's classic cumulative-ACK recovery, recorded in reports.
  PRR does not replace SACK loss selection or CC's congestion target.
- [x] **35. BBR** — BBRv1 pinned to Linux v4.19, with unique delivery sampling,
  min RTT, startup/drain/probeBW/probeRTT and actual virtual pacing for data and
  retries. ECN and PRR combinations are rejected. Kernel TSO/GSO and long-term
  policer detection are omitted. This is a declared model, not BBRv2/v3 or a
  scientifically validated Linux implementation.
- [x] **36. Time-based queue signaling** — deterministic per-packet
  `sojournThreshold`, using original enqueue time at dequeue. It shares the
  existing CE/ECE/CWR path; Not-ECT selection drops before consuming service.
  Tail drop and occupancy threshold remain available, and every policy retains
  hard overflow. No CoDel interval or adaptive drop controller is implemented.
- [x] **Stage 6. Per-flow TX and DRR** — shared scheduler boundary and queues
  keyed by TCP tuple plus direction; keyless control traffic has one class per
  directed output. Equal 1500-byte quanta, fixed run-wide policy, existing
  branch capacities and default FIFO are preserved. Busy branches freeze credit.
- [x] **Stage 7. WFQ** — nonpreemptive finish-label selection with an equal-weight
  reference server, exact whole-byte labels with 64-bit fractional clock precision
  and deterministic sequence
  ties. Reference debt survives physical departure and relevant retirement.
  FIFO remains inside each flow. Tests cover unequal packet sizes with weights
  1:1, not configurable unequal weights. Independently blocked outputs do not
  have the usual single-server GPS packetization guarantee.
- [x] **LB-NIC. Forwarding and interface profiles** — fixed `nat`/`dsr`/`tunnel`
  and independent fixed `shared`/`separate` resource selection. NAT/shared is the
  baseline. Direct TCP replies bypass LB RX/TX/CPU/grants while probes/reports
  retain their LB paths. IPIP adds 20 wire bytes and decapsulates before backend
  CPU. Separate RX/TX resources have explicit rate/queue timeline edits; TX
  scheduling precedes NIC serialization and reserved access-link handoff.
  Aggregate interface buffers and branch quotas share packet storage and one
  canonical queue-drop ledger. SNAT, NIC drivers/RSS/NAPI and IP fragmentation
  remain unsupported. These profiles enable controlled comparisons; they do not
  establish hardware accuracy or a ranking of LB algorithms.

Scenariusze ataków i opcjonalna ochrona — zakresy 37–41 w E7:

- [ ] **37. Scenariusz SYN flood** — czasowany generator nowych prób bez
  końcowego ACK, z konfigurowalnym tempem i kluczami przepływów. Legalni klienci
  działają niezależnie przed atakiem, podczas niego i po jego zakończeniu.
- [ ] **38. Backlog i limity handshake** — konfigurowalne pojemności backlogu
  backendu oraz tablicy przypisań LB, z osobnymi licznikami i przyczynami odrzuceń.
  Uporządkować rozliczanie SYN, duplikatów, poprawnego ACK i wygaśnięcia,
  w tym retransmisje SYN-ACK potrzebne do poprawnego przebiegu handshake.
  Jawnie oddzielić skończone zasoby od opcjonalnych reguł dopuszczania prób.
- [ ] **39. Rate limiting** — opcjonalny token bucket aktualizowany czasem
  wirtualnym. Konfiguracja określa limit, jednostkę, burst, zakres (np. globalny
  lub per źródło) oraz miejsce egzekwowania w ścieżce LB lub backendu.
- [ ] **40. SYN cookies backendu** — opcjonalny profil, w którym poprawny ACK
  pozwala utworzyć stan połączenia bez wcześniejszej rezerwacji wpisu backlogu.
  Konfiguracja określa warunek włączenia cookies. Model uwzględnia obsługiwane
  opcje TCP i koszt hosta; cookies nie chronią automatycznie mapowań LB.
  SYN proxy na LB pozostaje osobnym, nieobjętym tym commitem rozszerzeniem.
- [ ] **41. Porównanie ochrony w scenariuszach ataków** — presety i wspólne
  raportowanie dla konfiguracji z ochroną oraz bez niej, w tym kombinacji
  obsługiwanych mechanizmów. Mierzyć powodzenie i czas handshake legalnego ruchu,
  goodput, zajętość zasobów oraz liczbę, miejsce i powód odrzuceń.

Każdy mechanizm otrzymuje konfigurację, walidację, przełącznik włącz/wyłącz,
odpowiednie metryki i testy przy implementacji; 41 zbiera porównawcze przebiegi,
nie odkłada testów poprawności wcześniejszych zakresów. Są to modele L4 w czasie
wirtualnym, bez aplikacji. Szczegółowy zakres i podział na mniejsze commity
ustalimy przed tym blokiem; nie wdrażamy ochrony przy modernizacji konfiguracji.
Semantykę ataku i ochrony opisuje sekcja 1.13.

**Stage 9 audit status — 2026-12-05:** the implemented transport/network changes
received agent correctness, code-quality and final reviews, focused regression
tests and complete suite checks. The user's manual review below is still pending.
The older ten-agent scan remains a separate pre-validation task; per-stage agent
reviews do not establish that it has been run. External stage 10 is deferred.

- [x] **Agent audit of the implemented client/TCP/network boundaries** — TCP
  retains protocol states, byte ranges, windows, timers, recovery and pacing;
  clients retain identity and workload. Network resources retain their own
  admission, serialization and drop ledgers. This does not add an application model.
- [ ] **Dokładne review autora po refaktorze** — przegląd całego codebase,
  granic odpowiedzialności, semantyki, nazw, komentarzy, testów i czytelności.
- [ ] **Powtórny niezależny przegląd backendu przed ns-3** — po dalszej
  implementacji i przed commitem 42 powtórzyć skanowanie z 2026-11-04:
  10 niezależnych agentów bez wzajemnego kontekstu szuka uproszczeń,
  zbędnego stanu, duplikacji i problemów czytelności wyłącznie w backendzie.
  Następnie osobny agent scalający weryfikuje uwagi w kodzie, usuwa duplikaty,
  rozstrzyga sprzeczności i ustala priorytety P1–P5. Rozpatrzyć oraz poprawić
  pozostałe uwagi z obecnego przeglądu. Dwa P2 wdrożono w osobnych commitach:
  `f1c7f8b` zachowuje wejściowy i znormalizowany scenariusz przez cały start;
  `15d527a` zastępuje atrapy serwerów rekordami kandydatów i wyborem indeksu.
  Nie zakładać, że wszystkie dawne uwagi nadal obowiązują.
- [x] **Agent review fixes and regression tests** — implemented per stage,
  including virtual timing, optional-feature fallback, resource charging,
  lifetime checks and unchanged default-run comparisons.
- [ ] **Poprawki i testy po ręcznym review użytkownika** — rozpatrzyć uwagi autora, następnie
  uzupełnić lub przebudować testy jednostkowe TCP i generatora oraz integracyjne
  przebiegi transportu. Dopiero po tym rozpocząć porównanie z ns-3. To końcowy
  etap porządkowania i rozbudowy testów; bieżące zmiany nadal sprawdzamy
  odpowiednimi testami regresji.

Uwagi z przeglądu backendu 2026-11-04 odłożone do powyższego etapu:

- P3: callback ostatniego ACK wywołujący `Close()` może pominąć sukces transferu;
  usunięcie zbędnego `scenarioSummary`; połączenie map `byKey` i `connections`;
  prostsza decyzja o invalidacji dokumentu topologii przy jawnym kontrakcie
  niezmienności zasobów; przeniesienie starego pełnego grafu do testów
  i konsolidacja powtarzanych testów projektora.
- P4: kontekst na `startRequest`; redundantny stan buforów TCP przy zachowaniu
  kontraktu skończonego źródła; wspólna arytmetyka backoff; usunięcie `queuedAt`
  z egress; prywatne `Link.TryStart`; wspólne `configuredCongestion`;
  martwy rejestr protokołów i nieużywana powierzchnia drain;
  lokalny stan i pauzy CUBIC; konsolidacja helperów testowych.
- P5: świadoma decyzja o skrajnej walidacji całkowitego czasu pacingu.

To lista do ponownej weryfikacji, nie zgoda na automatyczne usuwanie zabezpieczeń.
The old suggestion to remove egress `queuedAt` is obsolete: sojourn AQM now
requires that original virtual enqueue timestamp.
Zachować właściciela DES, kolejność zdarzeń, odrębność cykli życia endpointów/LB,
kontrole tożsamości callbacków oraz semantykę nil/zero i dokładnych liczb.

Porównania i kalibracja na gotowej podstawie — odłożone 2026-12-05 do późniejszej
pracy naukowej, poza obecnym wykonaniem etapów 1–9:

- [ ] **42. Walidacja TCP względem ns-3** — porównanie wybranych
  mechanizmów transportu. Dopasować także skalowanie okna, procedurę recovery
  oraz interfejsy i współdzielone zasoby; sama zgodność nazw algorytmów CC
  nie oznacza identycznego profilu TCP ani topologii.
- [ ] **44. Kalibracja względem IPVS** — pomiary konkretnego środowiska Linux
  i niezależna walidacja modelu.

Dawne zakresy 43 (baseline przepływowy) i 45 (porównanie poziomów modeli)
przeniesiono do [badawczego Future Work](#future-work-modele-low-i-medium-oraz-adaptive-fidelity).
Nie nadajemy im teraz terminów ani nowych numerów. Walidacja istniejącego
pakietowego TCP względem ns-3 (42) i kalibracja Linux/IPVS (44) pozostają osobne.

Zakresy optymalizacji 46–47 realizujemy w E9 po E8, według rozpiski epików.
Nie wymagają wcześniejszego ukończenia walidacji z zakresów 42 i 44:

- [ ] **46. Profilowanie i benchmarki komponentów** — pomiary CPU, alokacji,
  pamięci, kolejek i raportowania oraz wybór kosztów do optymalizacji.
- [ ] **47. Optymalizacje silnika sekwencyjnego** — poprawki wynikające
  z profilowania, z zachowaniem semantyki i wyników modelu.

Dawne zakresy 48–50, workery, lock-free i pozostałe pomysły równoległości
przeniesiono poza tę listę do
[Future Work](#future-work-równoległość-i-komunikacja-między-procesami).
Nie nadajemy im teraz nowych numerów ani kolejności wykonania.

Bieżąca lista kończy się na zakresie 47. Wspólny kontrakt, adaptery i inne
implementacje balancerów zachowujemy w [Future](#future-adaptery-i-inne-load-balancery),
bez numerów commitów ani terminu realizacji.

**Review autora projektu:** po końcowym audycie granic klienta i TCP, przed
walidacją z ns-3 (42), wykonać dokładny przegląd i rozpatrzyć uwagi oraz uzupełnić
testy. Przed późniejszymi pomiarami IPVS (44), testami innych balancerów
i tworzeniem adapterów potwierdzić aktualność tego review i sprawdzić późniejsze
zmiany. Zakres zapisano też w TODO na końcu dokumentu, bez osobnego numeru commita.

Kontrakt konfiguracji czasowej z zakresu 23 dotyczy zmian naszego scenariusza;
jest osobny od przyszłego kontraktu różnych balancerów i od obecnych DTO
frontendu/CLI w `http/contract`. Walidacja z ns-3 (42) i pomiary Linux/IPVS
(44) remain deferred external-validation work; they do not require a separate
implementation of a real balancer or a common IPVS adapter. The older statement
that they are the next active implementation steps is superseded.

SYN flood i opisane mechanizmy obronne z 1.13 mają numery 37–41.
Pozostałe wymagania L4 z 1.13 pozostają w zakresie projektu;
bieżąca lista nie nadaje im jeszcze osobnych numerów. Podgląd topologii na osi
czasu z 1.8.6 i Results z 1.8.7 mają konkretne commity w blokach E1–E4 poniżej.
Losowe profile z przeglądu 2026-11-10 mają osobny blok E5 po transpilatorze.
Osobny panel chaosu nadal pozostaje rozszerzeniem poza tym podziałem;
scenariusze skoków ruchu wyrażamy zwykłymi zmianami konfiguracji w `states`.
Results działa również dla stałych scenariuszy i nie wymaga transpilatora.
Poziomy Low/Medium/High i adaptive fidelity należą wyłącznie do
[badawczego Future Work](#future-work-modele-low-i-medium-oraz-adaptive-fidelity),
poza bieżącym planem commitów TCP i optymalizacji E9. Optymalizacje sekwencyjne tworzą E9,
obejmujący zakresy 46–47. PDES, workery, kolejki lock-free i wielosesyjność
są w Future Work; DSL TX i szczegółowy RSS/NAPI również pozostają odłożone.
DSL TX jest osobnym pomysłem niż język konfiguracji z E4.

## Struktura backendu — refaktor 2026-12-04

**Nazewnictwo plików i katalogów — 2026-12-04:** w całym utrzymywanym kodzie
backendu, frontendu, skryptów i dokumentacji nazwy wieloczłonowe zapisujemy
w `kebab-case`, np. `control-plane.go`, `congestion-control/` i
`topology-node-view.tsx`. Identyfikatory Go/TypeScript oraz nazwy pól kontraktu
pozostają zgodne z regułami języka. Zachowujemy wymagane sufiksy Go (`_test.go`,
`_windows_test.go`), nazwy konfiguracyjne narzędzi, katalog `testdata` i istniejące
nazwy migracji SQL zapisane w rejestrze PostgreSQL. Historyczne artefakty pomiarów
pozostają niezmienione. Pełna zasada i wyjątki:
[docs/naming-conventions.md](../docs/naming-conventions.md).

Wdrożono lokalnie uzgodniony podział, bez commita i bez zmiany modelowanej
logiki. Punktem wejścia do dokumentacji jest [simulator/docs.md](../simulator/docs.md).

```text
simulator/
  main.go
  engine/                 # Czas wirtualny i kolejka zdarzeń.
  algorithms/             # Wybór backendu i obliczanie capacity.
  cmd/                    # Narzędzia terminalowe.
  nodes/
    client/
    server/
    balancer/
      internal/           # Prywatne części implementacji balancera.
  http/
    server/               # Trasy HTTP i WebSockety.
    live/                 # Sesje, cykl życia runu i publikacja.
    presentation/         # Projekcje obserwacji i raporty, także dla CLI.
    contract/             # Wspólne formaty danych HTTP, WS, CLI i wyników.
  internal/
    app/                  # Konfiguracja CLI i start aplikacji.
    host/                 # Wspólny model CPU węzłów, pomiarów i sterowania.
    experiment/
      scenario/
        models/           # Typy wejściowe i rozwiązane oraz ścisły kodek JSON.
        validators/       # Lokalne ograniczenia i zgodność ustawień.
        resolution/       # Defaults, profile, tożsamość w czasie i samplery.
        compilation/      # Gotowy plan, różnice stanów i kopie do odczytu.
      simulation/         # Świat, tworzenie węzłów i spięcie topologii.
      execution/          # Wykonywanie przebiegu, pacing i metadane.
    network/
      packet/             # Pakiet, klucz przepływu, IPv4 i pola nagłówków.
      links/              # Link, Ingress, Egress i ich prywatne kolejki.
      protocols/tcp/      # Wspólne typy; sender, receiver, SACK i algorytmy CC.
    control-plane/
      measurements/       # Próbki zasobów i dostarczone obserwacje sond/raportów.
    randomness/           # Rozkłady, samplery i generatory per zasób/zjawisko.
    results/
      metrics/
      recording/
      storage/
    test-support/
```

**Doprecyzowanie granic — 2026-12-04:** `nodes/` wyniesiono ponad `internal`;
komunikację z frontendem zebrano w `http/{server,live,presentation,contract}`.
Prywatne helpery LB pozostają w `nodes/balancer/internal`. `presentation`
i `contract` nadal obsługują również CLI oraz zapis wyników — nie wymagają
uruchomienia serwera HTTP. Wspólne uruchamianie i persystencja pozostają
w `internal/app` i `internal/results`. To zmiana położenia pakietów,
importów i dokumentacji, bez zmiany modelowanej logiki.

Po przenosinach pełne testy Go przechodzą. Wszystkie 42 przebiegi ponownie
zachowały identyczne invarianty: 37 721 259 zdarzeń w każdym zestawie.
Wynik: [invariant-after/summary.json](../.repo-backups/http-nodes-move-2026-12-04/invariant-after/summary.json).

`scenario` zachowuje małe wejście `DecodeDocument`, `EncodeDocument`,
`EncodeNormalizedDocument`, `Normalize` i `Compile`. Modele wejściowe oraz
rozwiązane dzielą jeden pakiet, z osobnymi plikami. Przygotowanie ustawień
wywołuje walidatory etapowo; kompletna walidacja i kompilacja kończą się przed
Start. Nie utworzono drugiego kontraktu JSON ani zgodnościowej kopii scenariusza.

`network/links` zachowuje razem prywatną obsługę Link/Input/Output. TCP nadal
posiada bufory, okna i timery endpointów; przypisania klient–backend i timeouty
mapowań pozostają w LB. Konkretny `deliveryTarget`, kontrola życia węzłów oraz
wiązanie scenariusza i losowości z zasobami należą do `simulation`.
Wspólne wartości TCP nie importują swoich implementacji, a polityki sterowania
korzystają z dostarczonych obserwacji. Pomiar zasobów jest osobnym podpakietem
`control-plane/measurements`, bez zależności od polityk.

**Uzupełnienie — 2026-12-04:** wspólny model CPU przeniesiono z `host/` do
`internal/host/`. Współdzielenie go przez węzły, pomiary i control plane nie
wymaga publicznego pakietu poza `internal`. Kod produkcyjny hosta pozostał
bajtowo identyczny; zmieniono importy, reguły architektury i odnośniki.
Pełne testy, build i vet przechodzą, a ponowne porównanie wszystkich 42
przebiegów zachowuje identyczne invarianty. Artefakt:
[invariant-host-after/summary.json](../.repo-backups/folder-refactor-2026-12-04/invariant-host-after/summary.json).

**Usunięcie wspólnego pakietu typów — 2026-12-04:** `model/` zlikwidowano,
przenosząc deklaracje do właścicieli, bez aliasów zgodnościowych ani nowego
ogólnego worka na typy:

- `server.State` jest odczytową migawką backendu; ten sam pakiet posiada
  `RateLimitConfig`, `RateLimitsConfig` i `AdmissionStats`.
- `balancer` posiada `LBMode`, etykiety trybów, domyślne timeouty mapowań
  i `ChaosConfig`, którego zachowanie pozostaje bez zmian.
- `control-plane/measurements` posiada wiadomość `Probe`, jej rozmiar,
  `HealthCheckConfig` i wartości domyślne sond. Ten pakiet nadal jest niezależny
  od polityk i węzłów; backend może odpowiedzieć na sondę bez zależności od LB.
- Stała jednostki workloadu stała się prywatnym `payloadUnitBytes` przy jedynym
  miejscu użycia w normalizacji. Jej wartość i przeliczanie pozostały identyczne.
- Nieużywany interfejs `Entity` usunięto; nie miał żadnych odwołań.

Zachowano kolejność pól, układ danych, stałe, domyślne wartości, metody walidacji
i kontrakty wyjściowe. Reguły architektury zabraniają powrotu importów `model`.
Code review i code-quality review nie wykazały pozostałych uwag. Pełne testy,
build i vet przechodzą; 42 przebiegi znów dają identyczne invarianty:
[invariant-model-after/summary.json](../.repo-backups/folder-refactor-2026-12-04/invariant-model-after/summary.json).

Każdy z 222 utrzymywanych katalogów backendu ma krótki angielski `docs.md`;
sprawdzono kompletność i względne odnośniki. Poprawiono importy, ścieżki fixture,
komendy benchmarków, generator TypeScript i bieżące przewodniki. Stare źródła
pomiarowe z `simulator/bin` zachowano w ignorowanym archiwum poza modułem,
żeby `go test ./...` nie traktował historycznych kopii jako bieżących pakietów.

**Dowód zachowania invariantów:** binarkę referencyjną zbudowano przed
przenosinami. 42 przypadki uruchomiono dwukrotnie przed zmianą i porównano
z nową binarką: 37 721 259 zdarzeń w każdym zestawie, wszystkie raporty zgodne.
Pomijano wyłącznie `manifest.build` i `result.WallTime`; liczniki, kolejność
tablic, czasy wirtualne, wyniki transferów, profile losowości i hashe wejścia
porównywano dokładnie. Zakres obejmuje wszystkie algorytmy LB, TCP ze stratami,
SACK/ECN/delayed ACK, procesy losowe, zmiany topologii, control plane, sondy
i ochronę przed SYN flood.

Code review, code-quality review i końcowy niezależny review nie wykazały
pozostałych zmian semantyki ani utraty testów. Zachowano wszystkie 1363
pierwotne punkty wejścia testów, benchmarków i przykładów. Poprawki testowe
dotyczą ścieżek oraz bariery rejestracji WebSocket: istniejący wyścig odtworzono
także w starej wersji; po dodaniu oczekiwania na początkowe idle test przeszedł
100/100 powtórzeń bez zmian produkcyjnego lifecycle ani timeoutów testu.
Pełne `go test ./...`, `go build ./...` i `go vet ./...` przechodzą; testy SQL
wymagające `LB_TEST_DATABASE_URL` pominięto, ponieważ lokalny PostgreSQL nie był
dostępny. Testy frontendu: 1069/1069, kontrakt komend pozostał niezmieniony.

Artefakty i szczegółowy zakres porównania:
[INVARIANT_COMPARISON.md](../.repo-backups/folder-refactor-2026-12-04/INVARIANT_COMPARISON.md),
[wynik porównania](../.repo-backups/folder-refactor-2026-12-04/invariant-after/summary.json),
[diagnoza testu lifecycle](../.repo-backups/folder-refactor-2026-12-04/LIFECYCLE_FLAKE_DIAGNOSIS.md).
Historyczne ścieżki w starszych opisach optymalizacji pozostają odniesieniami
do tamtych wersji kodu. Refaktor nie realizuje jeszcze TCP-WS, PRR, BBR,
nowych polityk kolejek ani dodatkowych trybów forwardingu.

## Rozpiska epików E1–E9

Kolejność wykonania to P0 → E1 → E2 → E3 → E4 → E5 → E6 → E7 → E8 → E9.
Punkty P0–E5 opisują osobne commity z własnymi testami odpowiednimi do zmiany.
E6–E9 są na razie planem bloków funkcjonalnych; później rozbijemy je na
commity wielkości odpowiedniej do review. Wspólne scenariusze E2E nie zastępują
testów poszczególnych zmian.
Zakresy można jeszcze podzielić po ocenie rzeczywistego diffu; nie łączymy
kilku niezależnych odpowiedzialności tylko po to, żeby zmniejszyć liczbę commitów.
To rozpiska do realizacji, bez wdrażania funkcji w tej aktualizacji dokumentu.

### Przygotowanie P0: identyfikacja i komunikacja przed epikami

Uzupełnienie po pięciu niezależnych review, zatwierdzone 2026-11-08.
`runId` już występuje w obecnym API; rozszerzamy jego gwarancje i użycie.
To przygotowanie kontraktu sterowania/telemetrii, bez zapisywania wyników
na backendzie i bez zmiany kolejności epików.

1. **P0.1. Jednoznaczna tożsamość i kontekst przebiegu — wdrożone lokalnie
   2026-11-08, bez commita Git** — identyfikator
   niekolidujący po restarcie backendu, spójny w HTTP/WS. Przebieg udostępnia
   wersję modelu, dostępne dane builda i hash rzeczywiście uruchomionego
   dokumentu, wykorzystując manifest CLI zamiast drugiego zestawu metadanych.
   `runId` korzysta z 128 bitów losowości niezależnych od seeda symulacji.
   Wspólny `ExperimentContext` zawiera model, build, SHA-256 kanonicznego wejścia
   i faktyczne ustawienia wykonania. HTTP zwraca go w `experiment`, WS w
   `simulation.experiment`; pełny scenariusz pozostaje w HTTP i manifeście CLI.
   Idle nie zawiera metadanych poprzedniego przebiegu. Format manifestu CLI
   zachowuje dotychczasowe pola; frontend waliduje wspólny kontekst obu transportów.
2. **P0.2. Adresowany Stop i potwierdzenia komend — wdrożone lokalnie,
   bez commita Git** — wymagane docelowe `runId`
   i `commandId`, sprawdzenie celu przy przyjęciu oraz wykonaniu, jednoznaczne
   potwierdzenie/odrzucenie. Opóźniony Stop przebiegu A nie może zatrzymać B;
   puste `idle` nie jest potwierdzeniem konkretnej komendy.
   Stop przenosi oba ID w kopercie WS i otrzymuje osobne `commandResult`
   (`applied`/`rejected`) wyłącznie na połączeniu nadawcy. Sukces oznacza
   zakończone czyszczenie przez właściciela modelu; odpowiedzi mają osobną,
   ograniczoną kolejkę, której przepełnienie zamyka połączenie.
   Rezerwacja ID obejmuje Start przed utworzeniem świata, także starszą ścieżkę WS.
   Można wyczyścić również zakończony/nieudany run; drugi oczekujący Stop jest
   jawnie odrzucany. Frontend rezerwuje intencję przed wysłaniem, dopasowuje oba ID
   i po rozłączeniu zgłasza niepewny wynik bez automatycznego ponowienia.
   Nowe wyniki skorelowane dotyczą w tym zakresie Stop; pozostałe komendy
   zachowują dotychczasową obsługę. Kolejność odpowiedzi względem końcowej próbki
   i trwałość wiadomości zakończenia doprecyzowuje wdrożone P0.4.
3. **P0.3. Numerowanie publikacji metryk — wdrożone lokalnie,
   bez commita Git** — monotoniczny numer w ramach
   przebiegu nadawany przed kolejką zastępującą ramki. Kolektor może wykryć
   pominięte publikacje także bez reconnectu; powtórzenie nie udaje nowego pomiaru.
   `simulation.publicationSequence` to dodatnia liczba uint64 przekazana jako tekst
   dziesiętny, bez utraty precyzji w JavaScript. Nowy run zaczyna od 1; publikacje
   startowe, wywołane komendą i końcowe mają kolejne numery nawet przy tym samym
   czasie wirtualnym. Idle pomija pole, a zapisany snapshot wysłany ponownie
   po reconnect zachowuje swój numer. Backend nie czeka na potwierdzenia frontendu.
   Frontend śledzi numerację runu przed obsługą lifecycle i składaniem topologii:
   wykrywa luki, pomija duplikaty i starsze publikacje. Wyjątkiem jest jednorazowe
   odtworzenie widoku z duplikatu po reconnect, nadal bez nowego pomiaru.
   Pierwsza odebrana publikacja N ustanawia początek obserwacji; nie liczymy
   publikacji 1…N−1 jako utraconych. Stan jest ograniczony do ostatniej obserwacji
   i sumy braków, bez historii pomiarów ani odtwarzania pominiętych danych.
4. **P0.4. Niezastępowalne wiadomości lifecycle — wdrożone lokalnie,
   bez commita Git** — zakończenie i potwierdzenie
   zatrzymania nie trafiają do mechanizmu nadpisywania zwykłych snapshotów.
   Ustalić kolejność względem próbek i przekazanie końcowej próbki z jej numerem;
   nowy przebieg nie może po cichu wyprzeć końca poprzedniego. Utrata połączenia
   lub przepełnienie kanału krytycznego ma jawny wynik, bez obietnicy odtworzenia
   historii z okresu rozłączenia i bez backendowego archiwum Results.
   `simulationEnded` zawiera `runId`, przyczynę (`finished`/`failed`/`stopped`),
   końcowy snapshot z numerem publikacji oraz jego definicję topologii.
   Stop przed utworzeniem modelu przekazuje null zamiast udawanych pomiarów.
   Przy Stop próbka opisuje model przed czyszczeniem; jej status może być running,
   a przyczynę zakończenia określa koperta. Potwierdzenie Stop zawiera tę samą próbkę.
   Czyszczenie zakończonego runu używa zapisanego pomiaru bez drugiego zakończenia.
   Zakończenia i prywatne odpowiedzi mają wspólne FIFO o pojemności 8 na połączenie;
   zwykłe pomiary zachowują jeden zastępowalny slot. Zakończenie usuwa starszy
   oczekujący pomiar, a odpowiedź Stop zachowuje oczekujące idle. Kolejność na drucie
   to zakończenie przed potwierdzeniem; idle może dotrzeć przed albo po potwierdzeniu.
   Właściciel kolejkuje zakończenie przed zwolnieniem Start, a wcześniej przyjęty Stop
   wygrywa wyścig z naturalnym zakończeniem. Błędny starszy Start WS jest odrzucany
   prywatnie, bez nadpisania końcówki poprzedniego runu.
   Hub przechowuje tylko bieżący stan albo zakończenie: kolejny run i idle zastępują
   ten cache, bez archiwum. Przepełnienie FIFO zamyka połączenie i jest logowane.
   Frontend odbiera zakończenia synchronicznie przed renderowaniem, z osobnymi
   callbackami zakończenia i końcowej próbki. Korzysta z dołączonej topologii,
   walidując próbkę przed callbackami i zatwierdzeniem Stop; gotowy widok jest
   przygotowywany raz i współdzielony z obsługą zakończenia.
   Zachowuje ograniczony kontekst bieżącego i poprzedniego runu. Szybkie zakończenie
   działa również bez wcześniejszego running, a stary run nie nadpisuje aktywnego.
   Rozłączenie oznacza niepewność zakończenia obserwowanego aktywnego runu; sam
   reconnect ani kolejny run jej nie kasuje. Rozstrzyga ją zweryfikowane zakończenie
   tego samego runu. Nie gwarantujemy odzyskania pominiętej historii.

### Epic 1: konfiguracja czasowa, przeciążenia i podgląd topologii

1. **E1.1. Kontrakt v2 i odczyt dokumentu — wdrożone lokalnie, bez commita Git** — typy `fixed` i mapy
   `states: timestamp → {resources, workload}`, ścisły odczyt kluczy,
   przykłady oraz reguły tożsamości i dozwolonych zmian. Dla przebiegów v2
   jawnie odrzucamy ręczne `SetAlgorithm`/`SpawnClient`; zmiany opisuje harmonogram.
   Sam parser nie włącza Start.
   `Scenario` i `DecodeDocument`/`EncodeDocument` są osobne od działającego v1.
   Czytnik sprawdza wersję, kształt JSON, duplikaty, dokładne liczby i kanoniczne
   klucze nanosekundowe int64; pozostałe relacje osi czasu należą do E1.2.
   HTTP/CLI nadal odrzucają v2. Przykłady i reguły przejść są w
   [examples/scenarios/CONTRACT.md](../examples/scenarios/CONTRACT.md).
2. **E1.2. Walidacja backendowa i normalizacja całej osi czasu — wdrożone lokalnie, bez commita Git** — niezależne
   rozwiązanie pełnych stanów względem stałych defaults/profili; sprawdzenie
   timestampów, zakresów, referencji i zgodności tożsamości przed utworzeniem świata.
   `Normalize` zwraca oddzielny `Normalized` z ustawieniami fixed i pełnymi stanami
   uporządkowanymi liczbowo. Wymaga czasu 0 i `0 <= t < duration`; błąd dowolnego stanu
   odrzuca całość. ID nie wracają po usunięciu ani nie zmieniają roli; zachowany backend
   ma stały adres/port (równoważne zapisy IP i wielkość liter ASCII hosta są tożsame),
   grupa ma stałe startAt, nowa grupa nie zaczyna przed chwilą wstawienia.
   Limit adresów obejmuje sumę maksymalnych count każdej grupy w całym runie,
   również po jej usunięciu. Override może wskazać historycznie zarezerwowany indeks
   mimo obniżenia count; późniejsze zwiększenie nie legalizuje wcześniejszego override.
   Nie wyliczamy tu, czy dany klient faktycznie się urodził. `Client(index)` nadal dotyczy
   bieżącego budżetu; E1.12 musi uwzględnić aktualizacje łączy istniejących klientów
   ponad obniżonym count. Nie rozwijamy grup do pojedynczych klientów. Domyślne
   true/active backendu rozwiązujemy od nowa w każdym stanie. HTTP/CLI nadal odrzucają v2.
3. **E1.3. Walidacja frontendowa kontraktu v2 — wdrożone lokalnie, bez commita Git** — typy, dokładne timestampy
   i kontrola całego dokumentu przed Start. Wspólne poprawne i błędne przykłady
   sprawdzają zgodność reguł frontendu i backendu.
   `scenarios/validation.ts` udostępnia `parseScenario(text)` oraz `validateScenario(input)`.
   Ścisły parser zachowuje tokeny liczb do walidacji i wykrywa duplikaty po odkodowaniu
   kluczy; dekoder sprawdza strukturę, zakresy liczb i null zgodnie z DTO Go.
   Walidacja semantyczna używa BigInt dla czasów, limitów i historycznych rezerwacji,
   uwzględniając defaults, profile, TCP, CPU oraz niezmienność ID i endpointów.
   Zwracamy niezależny DTO, bez uruchamiania świata ani kompilacji przejść.
   Wspólny korpus `examples/scenarios/validation/cases.json` sprawdzają testy Go i TS,
   łącznie z niepoprawnym Unicode zastępowanym jak w encoding/json.
   Po review ujednoliciliśmy w v2 porównywanie hostów: ignorujemy wielkość liter
   ASCII, inne znaki Unicode porównujemy dosłownie. Dzięki temu tożsamość endpointu
   nie zależy od różnych tabel Unicode w przeglądarce i kompilatorach Go; v1 bez zmian.
   Obecny formularz, import i Start nadal używają v1; podłączenie wykonania v2 nastąpi
   w E1.13, a przełączenie UI i usunięcie v1 w E1.14.
4. **E1.4. Kompilacja przejść między stanami — wdrożone, commit `6874e4f`** — wykorzystanie uporządkowanych stanów,
   wyliczenie zmian zasobów i generatorów oraz odczyt konfiguracji dla czasu `t`.
   Gotowy plan wykonania powstaje przed Start, bez modyfikowania modeli runtime.
   `Compile` najpierw waliduje cały dokument przez `Normalize`, potem buduje
   prywatny `Compiled`. Stan początkowy odczytujemy przez `StateAt(0)`;
   `Transitions()` zawiera niepuste zmiany po czasie zero. Porównujemy backendy
   i grupy po ID, a listy operacji sortujemy po ID. Przestawienie deklaracji i
   równoważna pisownia endpointu nie wywołują aktualizacji. Flagi oddzielają zmiany
   łączy, CPU, polityk i metadanych. `ReplanArrivals` dotyczy wyłącznie Count/ClientGap;
   `LinksChanged` także historycznych indeksów override, `StreamChanged` przyszłych
   klientów. `Stopped` kończy generator, nie istniejące połączenia.
   Puste deklaracje pozostają widoczne przez `StateAt(t)`, z ostatnim timestampem
   nie większym od t; zapytania dopuszczają `0 <= t <= duration`, łącznie z końcem
   przebiegu. Fixed, stany i instrukcje nie udostępniają mutowalnych danych planu.
   Nie rozwijamy grup do klientów, nie przydzielamy adresów, nie planujemy narodzin
   ani zdarzeń silnika. E1.12 musi rezerwować stabilne zakresy adresowe według
   maksymalnych budżetów grup w całym runie, nie bieżącego Count.
5. **E1.5. Atomowe zdarzenie konfiguracji w DES — wdrożone, commit `ec59dff`** — jawny priorytet przed
   innymi zdarzeniami tego samego czasu, zastosowanie całego przejścia przez
   właściciela silnika i wznowienie pracy po zatwierdzeniu, bez kosztu wirtualnego.
   Unieważnienia definicji zbieramy do jednej spójnej rewizji po całym przejściu,
   publikowanej przed pierwszą próbką z nowymi ustawieniami.
   `ScheduleConfigurationAt` porządkuje zdarzenia według czasu, priorytetu
   konfiguracja/zwykłe i EventID. Zwykłe zdarzenia zachowują FIFO. Nie można
   dopisać konfiguracji w timestampie, w którym zwykła obsługa już się rozpoczęła,
   również po przerwaniu RunUntil limitem zdarzeń. Wszystkie przejścia planujemy
   przed wykonaniem pierwszego callbacku.
   `simulation.NewTimeline` sprawdza cały plan przed budową World. Na tym etapie
   rzeczywiście wykonuje wyłącznie zmiany nazw backendów; pozostałe zmiany
   odrzuca przez `ErrUnsupportedTimelineChange`, zamiast udawać ich wykonanie.
   Odrzuca też początkowe physicalAvailable=false/admin=drain. Konkretne wykonawce
   zasobów dochodzą w E1.6–E1.12, a wejścia CLI/HTTP pozostają przy v1 do E1.13.
   Przygotowane przypisania wykonują się jako jeden nieprzerywalny callback;
   zatwierdzenie konfiguracji i jej generacji następuje po wszystkich edycjach.
   Nie jest to uniwersalny rollback dla dowolnych callbacków. Limit zdarzeń nie
   rozcina przejścia, a zastosowanie ustawień nie dodaje czasu wirtualnego.
   `CurrentConfiguration` odczytuje ostatni zatwierdzony stan. Generacja konfiguracji
   unieważnia cache definicji w projectorze, również klientów i łączy o tych samych ID.
   Pierwsza próbka po zmianie ma jedną kompletną definicję i zgodną rewizję;
   odczyty nie zmieniają starego dokumentu. Kilka przejść między pomiarami daje
   próbkę ostatniego kompletnego stanu. SetAlgorithm/SpawnClients są blokowane
   dla świata v2, a Stop usuwa również przyszłe zdarzenia konfiguracji.
6. **E1.6. Zmienne parametry pojedynczego łącza — commit `a07eaeb`** — aktualizacja bitrate,
   podróży, strat, pojemności i polityki kolejki istniejącego Link; z określonym
   zachowaniem pakietów oczekujących, transmitowanych i podróżujących.
   Zmienione ustawienia unieważniają definicję żywej topologii także przy tych samych ID.
   Wdrożono przygotowane aktualizacje Link i oba kierunki łączy backendów w timeline.
   Klienckie aktualizacje sieci integrujemy w E1.12 z cyklem życia generatorów.
   Rozpoczęta transmisja zachowuje stare pasmo/straty/podróż; kolejka używa nowych
   parametrów przy starcie, bez utraty przyjętych pakietów i resetowania RNG/liczników.
   Pakiet, który po obniżeniu pasma nie zmieści się w czasie eksperymentu, pozostaje
   w obsłudze do końca zamiast powodować panic (FIFO oraz kolejki Output/Input).
7. **E1.7. Zmienne wspólne zasoby sieciowe LB — commit `509d92a`** — aktualizacja ingress,
   budżetu Egress i ich kolejek, z zachowaniem rozliczenia pracy oraz wspólnych limitów.
   Nowa rewizja zawiera aktualne limity i jest publikowana przed odpowiadającą próbką.
8. **E1.8. Zmienne zasoby CPU — commit `43b9953`** — rdzenie, koszt pakietu i FIFO LB/backendów;
   obsługa pracy w toku i przejścia kosztu do/z zera. Metryki uwzględniają
   zmieniający się dostępny czas rdzeni, zamiast mnożyć cały czas przez końcowe `cores`.
   Opublikowane ustawienia CPU także powodują odświeżenie definicji topologii.
9. **E1.9. Zmienna polityka LB — commit `0ebfebe`** — algorytm dla nowych przypisań oraz cztery
   timeouty dla istniejących i przyszłych mapowań, sprawdzane przy kolejnym cleanup.
10. **E1.10. Dodawanie i usuwanie backendów — commit `f63183b`** — uzgodnienie zbioru backendów,
    ich łączy i CPU według stabilnych ID; zachowanie odrębnego lifecycle klientów
    i zabezpieczeń przed callbackami usuniętych instancji. Zmiany publikowanych
    danych zasobów aktualizują definicję i rewizję topologii.
    Uwaga wykonawcza: DiscardPending łączy/Output zakłada globalne engine.Clear;
    usunięcie pojedynczego backendu potrzebuje bezpiecznej emerytury zasobu,
    anulowania/unieważnienia callbacków oraz usunięcia wyjścia z heapu Egress.
    Historyczne liczniki łączy pozostają w raportach, a mapowania zdalnych klientów
    wygasają normalnie. Później dodany backend może być następnie edytowany:
    przygotowanie zmian nie może wiązać wszystkich zasobów wyłącznie przy t=0.
11. **E1.11. Dostępność i stan administracyjny backendów — commit `f4f43e8`** — awaria, powrót,
    drain i przywrócenie dopuszczania nowych połączeń. Rozróżnić stan fizyczny,
    decyzję administracyjną i zdrowie zaobserwowane przez LB; awaria nie może
    automatycznie informować LB ani zatrzymywać zdalnych klientów.
    Fizyczną dostępność sprawdza backend dla lokalnej obsługi/probe; admin drain
    wyklucza tylko nowe wybory LB, a zaobserwowane zdrowie zmienia checker LB.
    Nie odrzucać już przypisanego/retransmitowanego SYN tylko dlatego, że zaczął
    się drain. Recovery zachowuje liczniki i ustawienia, nie resetuje drain/zdrowia
    LB. Już wyemitowany SYN+ACK może dotrzeć mimo późniejszej awarii backendu.
12. **E1.12. Generatory klientów między stanami — commit `4b9997a`** — zachowanie postępu grup,
    zmiana przyszłych przyjść, dodawanie i kończenie generatorów oraz właściwe
    ustawienia klientów/łączy. Bez ponownego tworzenia istniejących klientów
    lub cofania ich planowanych przyjść do przeszłości.
    Grupy muszą mieć stabilne obiekty (mapa/pointer order), nie wskaźniki do
    rosnącego slice. Rezerwujemy zakresy po ID ze wszystkich stanów i maksymalnych
    Count, bez rozwijania klientów. Jeden arrival event na grupę; count/gap
    replanuje od max(stateTime,startAt) bez narodzin albo lastBornAt+gap po
    sprawdzeniu przepełnienia względem EndTime. Sieć/stream nie przesuwa terminu
    istniejącego arrival. Aktualizacja sieci istniejących klientów rozwiązuje
    historyczne override niezależnie od bieżącego Count i zachowuje stream z narodzin.
13. **E1.13. Migracja backendu na v2, CLI i HTTP — commit `e931206`** — podłączenie kompletnego
    walidatora, kompilatora i wykonawcy do wejść backendu; runtime korzysta
    bezpośrednio z fixed i skompilowanego planu, bez konwersji v2 do starego Normalized.
    Przejściowy adapter starego wejścia może utrzymać działający frontend do E1.14.
    Zachowujemy i hashujemy dokładnie ten sam kanoniczny dokument przyjętego runu
    w CurrentRun i raportach; kontekst WS wskazuje ten sam dokument hashem,
    bez powtarzania pełnego harmonogramu w każdej próbce. Nie wolno opisywać
    sfabrykowanego v1 hashem v2.
    Serie seedów modyfikują fixed.execution.seed i kompilują nowy plan dla każdego
    runu. Headless zmienia wykonanie/pacing, nie zapisany dokument ani jego hash.
    Zero czasu dozwolone historycznie w v1 nie może być po cichu zmienione na 1 ns.
    Pełny dokument
    w raportach oraz obsługa serii seedów. Błędny późniejszy stan blokuje cały Start;
    wejścia komend egzekwują zakaz ręcznych mutacji przebiegów v2.
14. **E1.14. Migracja obecnego frontendu i biblioteki — commit `25ac08c`** — dostosowanie draftu,
    dotychczasowego formularza, importu/eksportu, presetów i przykładów do v2.
    Edycja ustawień nie gubi innych stanów dokumentu. Kontrolki ręcznej zmiany
    algorytmu/spawnu są niedostępne dla uruchomionego v2; Stop pozostaje dostępny.
    Po przepięciu wszystkich wejść usuwamy kontrakt v1, jego codec, adaptery
    i testy utrzymujące stary format; CLI, HTTP, frontend, przykłady i raporty
    korzystają z jednego kontraktu. Nie dodajemy fallbacku ani importu v1.
    Edytor wybiera istniejący stan i modyfikuje wyłącznie fixed albo states[selectedAt],
    zachowując wszystkie pozostałe stany. Nowe ID muszą być wolne w całym runie;
    nowa grupa w późnym stanie ma startAt nie wcześniejsze od selectedAt, a obniżenie
    Count zachowuje poprawne historyczne override. Migrujemy też całą bibliotekę,
    przykłady oraz wspólne fixtures testowe; nie zostawiamy produkcyjnych aliasów v1
    wyłącznie dla wygody starych testów. Migrujemy również aktywne skrypty benchmarków
    (run-performance i run-telemetry-performance) na pola v2; archiwalne artefakty
    pomiarów pozostają historycznymi danymi.
    Nazwy typów i funkcji mogą wrócić do `Scenario`/`DecodeDocument`, bez sufiksu
    V2; numer wersji dokumentu nadal identyfikuje obowiązujący format.
15. **E1.15. Podgląd planowanej topologii w czasie — commit `c19c47a`** — czysta projekcja
    sprawdzonego stanu i wybór czasu na froncie. Podgląd z pliku pokazuje zasoby,
    limity i generatory; nie uruchamia pakietów ani nie przewiduje dropów.
16. **E1.16. Scenariusze zmian obciążenia i przeciążeń — commit `c8d8601`** — presety wykorzystujące
    zwykłe `states`: więcej klientów, zmiany łączy/CPU i powrót parametrów.
    Kontrolne przebiegi E2E i mały benchmark potwierdzają zmiany oraz ich koszt.

Przy migracji zachowujemy uruchamialne wejścia projektu. Do czasu ukończenia
wykonawców v2 pozostaje wewnętrzne albo jawnie odrzuca niewspierane przejścia;
nie wolno przyjąć dokumentu i uruchomić po cichu tylko stanu początkowego.
Przejściowy adapter starego wejścia służy wyłącznie etapowej migracji.
Po E1.14 pozostaje jeden format scenariusza; utrzymywanie dwóch wersji
ani automatyczna zgodność wsteczna nie są celem projektu.

### Epic 2: wygodna edycja i uruchamianie konfiguracji

Poniższe commity opisują wykonanie z 2026-11-10. Ręczny formularz i operacje
stanów E2.2 zostały usunięte w uproszczeniu z 2026-11-11; obecny przepływ
to plik/preset/edytor JSON → walidacja → zastosowany dokument → podgląd/Start.

1. **E2.1. Edytor JSON z walidacją i zastosowaniem — commit `04ff69c`** — wklejanie całego
   dokumentu, wskazanie błędów i jawne zastosowanie do istniejącego draftu;
   niepoprawny tekst nie niszczy ostatniej poprawnej konfiguracji.
   Wykonano 2026-11-10: 259 testów frontendu, lint, TypeScript i build oraz
   przeglądarka (błąd/odrzucenie, odrzucenie edycji, blokady walidacji, dokładne
   liczby i pełne `states` w Start). Code review, osobny code-quality review,
   poprawka wspólnego formatowania przy limicie 2 MiB i końcowy review zakończone.
2. **E2.2. Wygodna edycja stanów — commit `e77bbce`** — wybór, kopiowanie, dodawanie,
   usuwanie i zmiana czasu pełnego stanu; formularz edytuje wybrany stan
   albo `fixed`, z ochroną `t=0` i pól tożsamości.
   Wykonano 2026-11-10: 270 testów frontendu, lint, TypeScript i build;
   code review, osobny code-quality review i końcowy review bez uwag.
   Przeglądarka: dokładne czasy >2^53 ns różniące się o 1 ns, Add/Copy/Move/Delete,
   ochrona stanu 0, granica duration, zakres wybranego stanu i blokady błędnych pól.
3. **E2.3. Spójny przepływ plik–edytor–formularz — commit `f033651`** — import/eksport i podgląd
   korzystają z jednego zastosowanego dokumentu; jawna obsługa niezastosowanych
   edycji i nieaktualnych odpowiedzi walidacji przed Start. Przykłady przechodzą
   import → edycja → walidacja → podgląd → eksport/reimport → uruchomienie.
   Wykonano 2026-11-10: 280 testów frontendu, lint, TypeScript i build.
   Code review → poprawka podstawy kolejnych edycji liczby zasobów → code-quality
   review → doprecyzowanie komentarzy i regresji → końcowy review bez dalszych uwag.
   Przeglądarka potwierdziła pełny przepływ z rzeczywistym backendem, zachowanie
   dużych liczb, profili, zerowych nadpisań i wszystkich stanów po eksporcie,
   reimporcie oraz Start. Sprawdzono też odrzucanie niezastosowanych pól,
   ponawianie zależnych edycji, blokady akcji oraz brak pobrania i nadpisania
   nowego formularza przez spóźnioną odpowiedź po zamknięciu strony.

Epic 2 zakończony w trzech osobnych commitach; każdy przeszedł uzgodniony pełny
przebieg testów i niezależnych przeglądów. Oczekuje na zbiorczy review autora.

### Epic 3: Results — historia metryk i eksport

Uzgodnienie wykonawcze 2026-11-10: wykonać E3.1–E3.9 sekwencyjnie, z osobnym
commitem po każdym etapie i pełnym przebiegiem jak przy Epicu 2:
implementacja i testy → niezależny code review → poprawki → code-quality review
→ poprawki → końcowy niezależny review → poprawki i końcowe sprawdzenia → commit.
Autor wykona zbiorczy review po ukończeniu epica.

1. **E3.1. Bezstratne liczby w telemetrii — commit `c151212`** — kontrakt i odczyt całkowitych
   liczników/limitów poza dokładnym zakresem JavaScript, także w definicjach HTTP.
   Wartości źródłowe pozostają dokładne przed kolekcją i eksportem; rzutowanie
   na przybliżone liczby służy wyłącznie wyświetlaniu/wykresom. Sam zapis XLSX
   jako tekst nie naprawia wcześniejszego zaokrąglenia w backendzie lub parserze.
   Wykonano 2026-11-10: natywne tokeny liczbowe Go w metrykach WS i stałych HTTP,
   dokładne źródło oddzielone od przybliżonego widoku, także dla ramek końcowych.
   Wszystkie testy Go, 284 testy frontendu, lint, TypeScript i build przechodzą;
   code review, code-quality review i końcowy niezależny review bez uwag P1–P3.
2. **E3.2. Format wyniku i kolekcja RAM — commit `9e39f0b`** — wersjonowane typy i zapis każdej
   odebranej próbki przed odbiornikiem widoku/Reactem; zachowanie kolejności,
   identyfikacji P0, numerów publikacji i jawne określenie budżetu pamięci.
   Wykonano 2026-11-10: kolekcja przed trackerem/Reactem, własne zamrożone źródła,
   archiwum definicji i jawne luki/reconnect; 32 MiB serializowanych danych,
   w tym 2 MiB rezerwy końcowej, maks. 8 przebiegów i 256 markerów na przebieg.
   298 testów, lint, TypeScript i build przechodzą. Code review wskazał P2
   przypisywania rozłączenia do A po starym snapshotcie podczas działania B;
   poprawka i regresje, code-quality review i końcowy review zakończone bez dalszych uwag.
3. **E3.3. Składanie wyniku i podsumowania — commit `0b82ce1`** — faktycznie uruchomiony scenariusz,
   archiwum definicji topologii, próbki i poprawne podsumowanie liczników,
   z wersją modelu, danymi builda i hashem konfiguracji z P0.1. Oznaczenie luk
   obserwacji oraz brakujących lub spóźnionych metadanych.
   Wykonano 2026-11-10: zamrożony wynik v1, pochodzenie scenariusza i manifestu,
   źródło końcowe z jawnym fallbackiem, ostatnie obserwacje usuniętych zasobów
   oraz dokładne zakresy brakujących publikacji. Metadane liczone w budżecie RAM.
   310 testów, lint, TypeScript i build przechodzą; rzeczywisty Go HTTP/WS zachował
   seed i limit 9007199254740993, manifest i 1024 B potwierdzonego payloadu.
   Code review, code-quality review i końcowy review bez uwag P1–P3.
4. **E3.4. Zakończenie oraz Stop z zapisem — commit `d4cbc58`** — intencje UI oparte na adresowanych
   komendach i niezastępowalnym lifecycle z P0; jeden kandydat wyniku po poprawnym
   końcu lub Stop z zapisem, zachowany przed resetem. Zwykły Stop, reset i błąd
   nie wywołują autozapisu. Przypadek opóźnionego Stop A po starcie B jest kryterium odbioru.
   Wykonano 2026-11-10: osobna sesja Results i przycisk Stop z zapisem, oczekiwanie
   na metadane/receipt Start, intencje przed wysłaniem i zachowanie niepewności po
   disconnect. Bounded historia zastępowanych ręcznie komend i rollback po błędzie.
   324 testy, lint, TypeScript i build przechodzą; rzeczywisty Go HTTP/WS potwierdził
   naturalny koniec, Stop z zapisem i Stop bez zapisu. Code review P2 (ignorowane
   odrzucenie nowej intencji po reconnect) i code-quality P3 (fałszywy komunikat
   o braku pamięci mimo udanego użycia rezerwy) poprawione; końcowy review czysty.
5. **E3.5. Repozytorium localStorage — commit `7386cd1`** — zapis, lista, odczyt i usuwanie;
   obsługa wersji, uszkodzonych danych i braku miejsca. Niezapisany kandydat
   pozostaje w RAM do ponowienia lub eksportu.
   Wykonano 2026-11-10: osobne rekordy i mały indeks, odzyskiwanie osieroconych
   danych, walidacja wersji/tożsamości/dokładnych liczb, zapis nad routami i jawne
   ponawianie po błędzie. 354 testy, lint, TypeScript i build przechodzą.
   Przeglądarka z Go: autozapis, Stop Save/Clear, reload, quota i Retry oraz
   zablokowane localStorage bez awarii aplikacji. Poprawiono P2 przyjmowania
   zaokrąglonych liczb i guard replayu, który musi zachować nowe końcowe dowody.
   Code-quality i końcowy review czyste. localStorage nie ma CAS dla jednoczesnego
   ponownego użycia tego samego ID; API wymaga świeżych UUID (zapewnia sesja).
6. **E3.6. Zakładka Results i szczegóły — commit `f069705`** — nawigacja obok Topology,
   pusta historia, lista, podsumowanie, kompletność obserwacji, usuwanie
   i ponowienie zapisu. Dostęp do zapisanych wyników bez połączenia z backendem.
   Wykonano 2026-11-10: paginowana historia, szczegóły i zasoby, kontekst modelu,
   kompletność, odzyskiwanie i usuwanie; małe oznaczenia usuniętych przebiegów
   chronią przed odtworzeniem przez cached end po reloadzie (256 znanych markerów).
   367 testów, lint, TypeScript i build przechodzą. Przeglądarka: offline, mobile
   bez overflow, recovery/corrupt JSON, cross-tab delete i brak resurrection.
   Poprawiono review P2 Delete wspólnego rekordu RAM/dysk oraz P3 wersji markera;
   quality P2 wymaga Unavailable dla niezmierzonych czasów klienta, nie zera.
   Końcowy niezależny review czysty.
7. **E3.7. Wykresy dostępnych metryk — commit `72b0ee0`** — szeregi względem czasu wirtualnego,
   jednostki i rozróżnienie liczników/tempa/obciążenia; luki i zmiany topologii.
   Uproszczenie rysowania nie usuwa zapisanych próbek; brak p99 pozostaje jawny.
   Wykonano 2026-11-10: pięć wykresów, dokładne delty ACK, semantyczne ID,
   przerwy obserwacji i ograniczony widok. 379 testów, lint, TypeScript i build
   przechodzą. Browser: rzeczywisty przebieg 22 próbek / 3 rewizje, wybór backendu,
   klawiatura i hover na 1280/390 px. Review poprawki P2 podziału punktów między
   serie i współrzędnych SVG; quality uproszczenia, końcowy review czysty.
8. **E3.8. Eksport pełnego JSON — commit `a9494b2`** — kompletny wersjonowany wynik z localStorage
   lub kandydata RAM, niezależnie od eksportu samej konfiguracji.
   Wykonano 2026-11-10: pełny artefakt z dokładnymi polami/nieznanymi polami,
   bezpieczna nazwa i lokalny Blob. 382 testy, lint, TypeScript i build przechodzą.
   Browser: offline JSON identyczny z rekordem 22 próbek; eksport kandydata RAM
   przy quota bez rekordu na dysku, następnie poprawny Retry. Wszystkie trzy review czyste.
9. **E3.9. Eksport XLSX — commit `5022dcc`** — arkusze z 1.8.7, z numerami próbek, ID zasobów,
   jednostkami i zachowaniem dokładnych liczb. Jawna obsługa limitów arkusza
   i dużych eksportów, bez cichego obcinania danych.
   Wykonano 2026-11-10: dziewięć logicznych tabel, pełna rekonstrukcja źródła,
   dokładne liczby, jawne availability i jednostki, dzielenie tekstu/arkuszy,
   bounded preflight oraz lazy ExcelJS 4.4.0 (939 kB / 271 kB gzip na żądanie).
   Limity: 25 tys. wierszy na arkusz, 100 tys. łącznie z nagłówkami, 750 tys.
   komórek, 16 MiB tekstu i 64 arkusze; przekroczenie kieruje do pełnego JSON.
   391 testów, lint, TypeScript i build przechodzą. Browser: zapisany wynik bez
   działającego backendu (23 386 wierszy), RAM przy quota (1760 wierszy), dokładny
   seed, brak częściowego pliku przy limicie i pełny JSON 100 001 pól testowych.
   Code review P3 kontekstu Summary i quality P3 definicji kolejek poprawione;
   końcowy P3 liczb subnormalnych poprawiony, ponowny końcowy review czysty.

### Epic 4: własny język konfiguracji, dokumentacja i transpilator

**Uzgodnienie — 2026-11-12:** język ma skracać opis intencji eksperymentu:
zasobów, obciążenia i zmian w czasie. Jest deklaratywny; nie dodajemy ogólnego
języka programowania ani drugiego wykonawcy scenariuszy. Wynikiem pozostaje
obecny JSON v2: `fixed` i pełna mapa `states`. Runtime symulatora korzysta
z dotychczasowej walidacji, przygotowanych przejść i jednego właściciela DES.

**Zawężenie zakresu — 2026-11-13:** jeden kompilator TypeScript na frontendzie,
w module `visualizer/src/scenario-language/`, niezależnym od Reacta i edytora.
Zamienia źródło na istniejący JSON v2; nie zmieniamy schematu, backendu ani
wykonawcy symulacji. Go CLI nadal przyjmuje gotowy JSON wyeksportowany z frontu.
Nie powstaje osobny kompilator CLI, pakiet Node ani most WASM.

Realizacja — 2026-11-13: użytkownik zatwierdził cały epic, wykonywany
sekwencyjnie z pełnym flow review, osobnym commitem i push po każdym punkcie.
E4.1 ukończono: `71b918d` — specyfikacja i statyczna para źródło/JSON.
E4.2 ukończono — semantyka czasu/zasobów i przykład burst/awaria/powrót.
E4.3 ukończono — lexer struktury, pozycje źródłowe i limity wejścia.
E4.4 ukończono — surowe liczby/jednostki bez utraty cyfr; błędne zapisy odrzucane.
E4.5 ukończono — komentarze, cytowane teksty i diagnostyka escape'ów.
E4.6 ukończono — AST i parser deklaracji skalarnych z pozycjami błędów.
E4.7 ukończono — parser nazwanych zasobów, profili i rekurencyjnych bloków.
E4.8 ukończono — parser harmonogramu i wszystkich uzgodnionych poleceń; 347 testów zielone.
E4.9 ukończono — dokładne B–EB, bajty kontra bity/s, limity i stringi dużych liczb.
E4.10 ukończono — czas, seed, liczniki, uint64 eventy, procenty, bool i tekst.
E4.11 ukończono — wersjonowane defaulty i wspólne reguły pól/aliasów/null/duplikatów.
E4.12 ukończono — pierwszy statyczny kompilator JSONv2, walidacja i deterministyczne endpointy; 358 testów.
E4.13 ukończono — wszystkie aktualne ustawienia TCP, istniejące zależności i jawne null.
E4.14 ukończono — zwarte grupy/strumienie/defaulty; CLI zakończyło 2 transfery, ACK 20000B.
E4.15 ukończono — CPU, kierunkowe łącza, polityki kolejek/ECN i timeouty mapowań.
E4.16 ukończono — profile/forward references, use i dziedziczenie zgodne z native JSON.
E4.17 ukończono — count/from backendów, limity przed alokacją i dokładne stabilne ID.
E4.18 ukończono — sparse client overrides po aliasie grupy/indeksu bez zmiany runtime ID.
E4.19 ukończono — native błędy walidacji przypisane do tokenów/bloków/profili/szablonów.
E4.20 ukończono — atomowy builder pełnych stanów, limity i liniowa obsługa źródłowych lokalizacji.
E4.21 ukończono — set dla LB/backendów/grup/slotów, konflikty i historyczne rezerwacje; szybki indeks overrides.
E4.22 ukończono — add backend/backends, pełne rezerwacje ID/IP i limity przed startem.
E4.23 ukończono — add clients z dokładnym czasem narodzin i zachowaniem generatorów.
E4.24 ukończono — down/up/drain oraz niezależne available/admin bez zmiany klientów/health.
E4.25 ukończono — stop arrivals; pełny timeline.lb zgodny z JSON, 389 testów i CLI5/5 transferów.
E4.26 ukończono — CodeMirror, motywy, zachowany draft/undo i blokady JSON/source; 390 testów i browserpass.
E4.27 ukończono — Compile and apply, diagnostyka CodeMirror i atomowe zachowanie JSON po błędach.
E4.28 ukończono — import/eksport .lb bez utraty komentarzy/CRLF, źródłowe diagnostyki; 395 testów.
E4.29 ukończono — wspólne tryby JSON/Language, zachowany tekst i blokady starego źródła; 396 testów.
E4.30 ukończono — referencja i pięć par .lb/JSON; 402 testy, lint/tsc/build,
świeże Go CLI dla pięciu przepisów i JSON pobranego z przeglądarki; pełny browser flow.
Ostatni commit: `575e9a7`. Cały Epic 4 zakończony i wypchnięty na main.
Każdy krok przeszedł code review, code-quality review i końcowy niezależny review.
Następny zakres: Epic 5 — opcjonalne profile losowe, po ustaleniu szczegółowego scope'u.

Poprzednią rozpiskę zastępujemy **30 mniejszymi commitami**: osobno lexer,
fragmenty parsera, rodziny ustawień, składanie zasobów i operacje czasowe.
Nie zmienia to numeracji E5 ani historycznych oznaczeń późniejszych zakresów 25–50.
Każdy commit zachowuje pełny flow implementacja/testy → niezależny code review
→ poprawki → code-quality review → poprawki → końcowy niezależny code review
→ poprawki i końcowe sprawdzenia → commit/push według uzgodnień wykonawczych.

#### E4 — uzgodniona struktura i semantyka

- Początek pliku opisuje przebieg, np. `run 180s seed 2333 speed 1`, ustawienia
  wspólne `defaults link 1GB travel 1ms queue 1024` oraz stały profil TCP,
  np. `tcp congestion reno mss 1460B`. Pozostałe właściwości mają jawne,
  wersjonowane defaulty; znaczenie pliku nie zależy od przypadkowych ustawień
  uruchomionego serwera lub flag CLI.
- Dla wielkości danych wspieramy wyłącznie `B`, `KB`, `MB`, `GB`, `TB`, `PB`,
  `EB`, jako wielokrotności 1000. Przy przepustowości `1GB` oznacza
  1 000 000 000 bajtów/s, przy payloadzie tyle samo bajtów całego transferu.
  `GiB`, `Mbps`, `Gbps` i inne warianty nie są aliasami tej składni i dają błąd.
  Dla czasów stosujemy osobne jednostki, np. `ns`, `us`, `ms`, `s`, `m`;
  ostateczny zestaw i reguły wartości ułamkowych ustala specyfikacja E4.1–E4.2.
- Przeliczenia są dokładne: backend nadal otrzymuje bity/s, bajty i nanosekundy
  zgodnie z kontraktem. Nie używać pośredniego niedokładnego `Number` do dużych
  liczb. `1EB` przepustowości daje 8×10^18 bitów/s i mieści się w obecnym `int64`;
  `2EB` przepustowości już nie. Rozpoznawana jednostka nie omija limitów danego pola,
  np. MSS, bufora TCP, liczby endpointów czy pojemności kolejki.
- Deklarujemy **dokładnie jeden** `balancer lb { ... }`. Rozpoznajemy `algo`,
  osobne `ingress` i `egress` oraz opcjonalny blok `host`. `egress` oznacza
  dotychczasowy wspólny `forwardingBitsPerSecond`, a nie kolejne fizyczne łącze
  z osobnym travel time/loss. Skróty algorytmów zapisujemy małymi literami:
  `rr` → `roundRobin`, `ran` → `random`. `p2c` zachowujemy jako kierunek
  dla późniejszego algorytmu; obecny kompilator nie może udawać jego obsługi.
  Przy pojedynczym LB polecenie `set balancer ingress 100MB` jest jednoznaczne.
- `backend api-1 { ... }` deklaruje jeden backend. `backends api { count 4;
  from 0; ... }` opisuje skrót rozwijany do `api-0`…`api-3`, a nie nową grupę
  runtime backendów. Średniki w tym opisie tylko rozdzielają pola w zdaniu;
  przykłady źródłowe używają osobnych wierszy. `from 0` może być pominięte.
  Wybrano ten zapis zamiast wcześniejszego `api-(INC=0)`.
- `clients regular { count 200; payload 100MB; every 20ms; link 10MB }` definiuje
  generator grupy. `count` jest budżetem narodzin, `payload` rozmiarem całego
  transferu pojedynczego klienta, a `every` odstępem narodzin klientów,
  nie przerwą między segmentami. Przy `add clients burst` w bloku `at 30s`
  generator rozpoczyna się od tego momentu; nie tworzymy klientów w przeszłości.
- Jawne nazwy pojedynczych endpointów języka mają postać `prefix-X`:
  prefiks bez cyfr, końcowy człon liczbowy. Dla grupy `regular` powstają nazwy
  `regular-0`, `regular-1` itd. Nazwa grupy, profilu i alias LB to inne kategorie
  niż ID pojedynczego endpointu. Analiza sprawdza kolizje rozwiniętych nazw
  z pojedynczymi deklaracjami i późniejszymi `add` w całym harmonogramie.
  Zmiana właściwości istniejącego zasobu zachowuje jego tożsamość.
- IP/port nie występują w podstawowej składni użytkownika. Kompilator ustala
  je deterministycznie przed Start i wypełnia wymagane pola JSON, z kontrolą
  kolizji/puli oraz stabilnością tożsamości w kolejnych stanach. Podgląd i runtime
  korzystają z tego samego wyniku. Nie dodajemy losowych adresów w trakcie
  tworzenia backendów ani zależności od kolejności wykonania gorutyn.
- `link` jest skrótem dla obu kierunków endpointu; `to-lb` i `from-lb` pozwalają
  nadpisać je osobno. Zapis `host { cores 4; packet-time 5us; queue 1024 }`
  opisuje zasób CPU. `host.queue` jest FIFO CPU, a kolejka linku FIFO sieci.
  `packet-time 0us` zachowuje obecny bypass kosztu hosta.
- Profile, np. `profile mobile { link 10MB; travel 20ms; loss 1% }`, mogą być
  używane przez `clients phones use mobile { ... }` i odpowiednie endpointy.
  Specyfikacja ustala jawne pierwszeństwo: defaulty → profil → ustawienia
  konkretnej deklaracji → kierunkowe nadpisania. Jawne zero zachowuje znaczenie
  kontraktu; pominięcie nie jest automatycznie zerem.
- Wszystkie deklaracje początkowe poprzedzają bloki `at`. Te muszą występować
  **ściśle rosnąco**, np. `20s`, potem `30s`; `30s`, potem `20s` jest błędem.
  Jednemu timestampowi odpowiada jeden blok; zmiany dla tego samego czasu
  zapisujemy razem. Stan początkowy reprezentuje zero, a dla `at` wymagamy
  `0 < t < run.duration`, zgodnie z obecnym zakresem stanów czasowych.
- Operacje takie jak `add clients`, `set balancer`, `down backend`, `up backend`,
  `drain backend` i `stop arrivals` opisują intencje. `down` zmienia fizyczną
  dostępność bez usuwania backendu ani natychmiastowej zmiany zdrowia widzianego
  przez LB, `up` ją przywraca, `drain` blokuje nowe przypisania, a zatrzymanie
  przyjść nie zabija utworzonych klientów. Nie dodajemy bezpośrednich powiadomień
  klientów o awarii ani reroutingu aktywnego TCP. Polecenia kompilują się do
  istniejących zasobów/obciążenia, a nie do osobnej kolejki akcji runtime.
- Blok `at` tworzy **jeden atomowo stosowany stan**. Kompilator sprawdza
  dozwolone zmiany, referencje, zakresy i konflikty wcześniej, rozwija wynik
  do pełnych stanów, a następnie waliduje cały JSON przed Start. Regułę zależności
  między poleceniami wewnątrz jednego bloku doprecyzować w specyfikacji; żadna częściowa
  konfiguracja nie jest widoczna handlerom pakietów w symulacji.
- Ustawienia przebiegu i TCP trafiają do istniejących pól `fixed`. Globalne
  defaulty i profile języka są rozwijane podczas kompilacji do obecnych pól
  JSON, bez nowej metadanej kontraktu. Żadnej z tych deklaracji nie zmieniamy
  wewnątrz `at`. Zmieniamy właściwości zasobów i obciążenia, które już dopuszcza
  bieżący kontrakt `states`.
- Pierwsza wersja korzysta wyłącznie z aktualnie dostępnych mechanizmów.
  `mss auto`, wiele LB, dowolna topologia, przyszłe algorytmy, pętle/funkcje
  oraz losowe profile E5 nie są milcząco akceptowanymi działającymi opcjami.

#### E4 — dokumentacja jako część języka

Powstaje jedna główna dokumentacja z czytelnym indeksem, utrzymywana wraz
z wersją języka i defaultów. Nie trzeba rozbijać każdego pola na osobny plik.
Obejmuje pięć części:

1. **Quick start** — mały kompletny przykład i wyjaśnienia deklaracji.
2. **Zasady języka** — jednostki, defaulty, dziedziczenie/profil, nazwy/ID,
   generowanie endpointów, tożsamość oraz semantyka `at`.
3. **Referencja ustawień** — dla każdego pola znaczenie, typ/jednostka,
   wartość domyślna, zakres, zależności oraz możliwość zmiany w czasie;
   jawne mapowanie do bieżącego kontraktu i lista obsługiwanych opcji.
4. **Przepisy na eksperymenty** — burst, awaria/powrót, wolny backend,
   CPU bottleneck i kierunkowo asymetryczne łącza.
5. **Błędy i diagnostyka** — niepoprawne źródła, komunikaty z pozycją oraz
   wskazówka poprawy; przypadki jednostek, kolizji ID, kolejności czasu
   i niedozwolonych zmian zasobów.

Dokumentacja zaczyna się w E4.1 i rośnie w każdym commicie. Przykłady mają
odpowiadające dokumenty JSON; od powstania kompilatora testy sprawdzają ich
kompilację/walidację, a istotne przypadki także odtworzenie znaczenia scenariusza.
Planowane funkcje są oddzielone od wdrożonych. Końcowy przegląd dokumentacji
nie zastępuje bieżących opisów, testów i przykładów.

#### E4 — commity do wykonania

Każdy punkt obejmuje własne testy i bieżącą aktualizację dokumentacji.
Zakres to jedna odpowiedzialność lub spójne zachowanie; nie tworzymy osobnego
pliku/pakietu dla każdej produkcji gramatyki. Każdy commit ma się budować i
przechodzić testy. Etapy lexer/AST są sprawdzane na swoim poziomie; rozpoznanie
składni nie oznacza jeszcze działającej kompilacji tej funkcji. Nieobsługiwany
fragment daje jawny błąd, a nie jest pomijany. Pierwszy działający emiter JSON
od razu używa obecnego frontendowego `validateScenario`; późniejsza diagnostyka
łączy jego błędy z pozycjami w źródle. Backend nadal niezależnie waliduje JSON
przed Start i nie otrzymuje kodu języka. Nie odkładamy ochrony danych i testów
do końca epica.

1. **E4.1. Zapis statyczny i początek dokumentacji** — ustalić literały,
   jednostki, nazwy, komentarze, kształt deklaracji i wersjonowanie kompilatora
   TypeScript niezależnego od UI. Quick start i przykład z oczekiwanym JSON.
2. **E4.2. Semantyka harmonogramu i zasobów** — ustalić dozwolone zmiany,
   tożsamość/kolizje, rozwijanie grup, konflikty w jednym `at` i mutowalność pól.
   Dodać przykłady heterogeniczny i czasowy oraz ich wynikowe JSON i błędy.
3. **E4.3. Lexer: struktura i pozycje** — identyfikatory, klamry, końce wierszy,
   koniec pliku i zakresy źródłowe; błędy niepoprawnych znaków z pozycją.
   Typy tokenów i pozycji powstają przy tym rzeczywistym pierwszym zastosowaniu.
4. **E4.4. Lexer: liczby i jednostki** — rozpoznawać liczbę, przyrostek jednostki
   i procent, zachowując dokładny tekst. Ten etap nie przelicza jeszcze wartości.
5. **E4.5. Lexer: komentarze i tekst** — komentarze, cytowane wartości tekstowe,
   uzgodnione escape'y oraz diagnostyka niedomkniętego tekstu/niepoprawnego escape.
6. **E4.6. Parser: deklaracje jednoliniowe** — `run`, `defaults`, skrócona
   konfiguracja `tcp` i wspólne odczytywanie par pole/wartość w AST.
   Sprawdzić brak wartości, koniec deklaracji i zbędne tokeny.
7. **E4.7. Parser: deklaracje nazwane i bloki** — `balancer`, `backend`,
   `backends`, `clients`, profile/`use` i wspólna rekurencja bloków ustawień.
   Obejmuje `host`, kierunki łączy i zagnieżdżone ustawienia TCP, nie tylko CPU.
8. **E4.8. Parser: bloki czasowe i polecenia** — AST `at`, `set`, `add`,
   `down`, `up`, `drain` i `stop arrivals`, bez wykonywania lub składania stanów.
   Błędy składni mają pozycje; walidacja semantyczna czasu następuje później.
9. **E4.9. Dokładne rozmiary i przepustowości** — przeliczenia B–EB, rozróżnienie
   bajtów i bajtów/s, zamiana na native bity/s i kontrola przepełnień/zaokrągleń.
   Przypadki m.in. 1460B, 1GB, 1EB, odrzucone 2EB przepustowości
   i niedozwolone przyrostki; limity rozmiaru danych są sprawdzane osobno.
10. **E4.10. Czas i pozostałe wartości skalarne** — dokładne jednostki czasu,
    liczniki, seed/maxEvents, bool, speed i procenty; sprawdzanie dziedzin oraz
    wartości niemożliwych do przedstawienia w typie docelowym.
11. **E4.11. Wersjonowane defaulty i reguły pól** — wspólna podstawa katalogu,
    aliasów i diagnostyki nieznanego/powtórzonego pola; znaczenie pominięcia,
    jawnego zera i null. Kolejne rodziny pól dodajemy razem z ich działającym
    mapowaniem w następnych commitach, zamiast implementować cały kontrakt naraz.
12. **E4.12. Pierwszy statyczny scenariusz** — `run`, podstawowe `defaults`/TCP,
    jeden LB i pojedyncze backendy, stabilne IP/porty oraz emitowanie poprawnego
    `fixed` + `states[0]`. Na tym etapie dopuszczalna jest pusta lista klientów.
    Już pierwszy emiter sprawdza cały dokument obecnym walidatorem frontendowym.
13. **E4.13. Pozostałe obecne ustawienia TCP** — odwzorować okna, RTO, zamykanie,
    SACK/ECN/delayed ACK i parametry obecnych algorytmów CC. Użyć istniejących
    zależności walidacyjnych; nie wdrażać nowego protokołu, `mss auto` ani BBR.
14. **E4.14. Statyczne grupy klientów** — count, payload, every, czas początku
    i pozostałe obecne ustawienia źródła; mapowanie nazw na grupę/indeks.
    Powstaje pierwszy pełny przykład języka uruchamiający rzeczywisty transfer.
15. **E4.15. CPU i kierunkowe ustawienia sieci** — bloki hosta LB/backendów,
    parametry kolejek/strat/travel i osobne to-lb/from-lb. Jawnie rozdzielić
    FIFO CPU, FIFO linku i współdzielone ingress/forwarding LB.
16. **E4.16. Profile i dziedziczenie** — definicje, `use`, referencje i kolejność
    nadpisań. Sprawdzić zgodność wartości pominiętych, jawnych zer i kierunków
    oraz równoważność profilu z tymi samymi jawnymi ustawieniami.
17. **E4.17. Skróty wielu backendów i tożsamość** — count/from, rozwinięcie ID,
    kolizje z pojedynczymi deklaracjami i deterministyczna rezerwacja endpointów.
    Rozwinięcie ma dawać wynik równoważny osobnym backendom.
18. **E4.18. Wyjątki pojedynczych klientów** — składnia ustalona w specyfikacji
    odwzorowuje istniejące sparse overrides JSON przez nazwę klienta i indeks.
    Nie tworzyć nowego modelu klienta ani nie zmieniać wewnętrznych runtime ID.
19. **E4.19. Diagnostyka semantyczna na źródle** — połączyć błędy walidatora
    i zależności między polami z odpowiednimi fragmentami języka, także dla
    profili i rozwiniętych zasobów; wskazać przyczynę i krótką sugestię poprawy.
20. **E4.20. Podstawa kompilacji timeline'u** — wewnętrzny builder pełnych
    stanów, zakres i ścisła kolejność timestampów, jeden blok na czas oraz
    końcowa walidacja całego dokumentu. To testowana podstawa kolejnych operacji,
    nie nowy runtime ani wymyślona funkcja pustych bloków dla użytkownika.
21. **E4.21. Zmiana istniejących zasobów przez set** — nakładać dozwolone
    zmiany LB, backendów i obciążenia na przygotowany stan. Odrzucać zmianę
    fixed/TCP/tożsamości; zachować zasadę jednej atomowej konfiguracji na `at`.
22. **E4.22. Dodawanie backendów w czasie** — pojedyncze i bulk `add`, pełna
    rezerwacja identyfikatorów/adresów przed Start, referencje i kolizje w całym
    harmonogramie. Zachować identyfikację istniejących backendów.
23. **E4.23. Dodawanie grup klientów w czasie** — start od czasu deklaracji,
    budżet narodzin, odstępy i stabilne ID. Skopiowany stan nie restartuje
    istniejącego generatora; klient nie może pojawić się przed swoim dodaniem.
24. **E4.24. Down, up i drain backendu** — odwzorowanie dostępności fizycznej
    i administracyjnej na obecny kontrakt. Awaria nie zmienia natychmiast wiedzy
    LB, nie zamyka klientów i nie reroutuje istniejących połączeń.
25. **E4.25. Zatrzymywanie przyszłych przyjść** — `stop arrivals` wykorzystuje
    istniejącą semantykę generatora i zachowuje utworzonych klientów. Sprawdzić
    czas graniczny i kompletne przykłady burst/awaria/powrót po kompilacji.
26. **E4.26. Podstawowy edytor języka** — edycja źródła, wsparcie składni
    i pozycje diagnostyczne; preferowany kandydat to CodeMirror. Źródło należy
    do draftu i zachowuje niezastosowane edycje oraz tekst przy nawigacji.
    Ten etap sam nie podmienia scenariusza i nie uruchamia symulacji.
27. **E4.27. Kompilacja, błędy i Apply na froncie** — podłączyć kompilator,
    diagnostykę i jawne zastosowanie do JSON/Planned topology przez obecny flow.
    Od pierwszego Apply działają blokady błędnego/niezastosowanego źródła,
    ochrona przed starszą odpowiedzią i walidacja backendu przed Start.
28. **E4.28. Import i eksport plików języka** — odczyt/zapis tekstu, limity
    wejścia i jasne błędy plików, zachowanie komentarzy oraz brak niejawnego
    uruchomienia. Import używa tego samego kompilatora frontendowego co edytor.
    Gotowy JSON eksportujemy obecnym mechanizmem; Go CLI przyjmuje go bez zmian.
29. **E4.29. Spójność źródło/JSON/presety** — jawne przełączanie i unieważnianie
    nieaktualnej reprezentacji. Rozszerzyć istniejące blokady na ładowanie
    presetów i edycję JSON; nie tracić tekstu źródłowego ani nie obiecywać
    odtworzenia komentarzy/skrótów z JSON.
30. **E4.30. Domknięcie dokumentacji i przepisów** — kompletna referencja
    obsługiwanych pól/defaultów/zmienności, pięć przepisów oraz diagnostyka.
    Sprawdzić kompilację przykładów i wynikowy JSON oraz uruchomienie jego
    eksportu przez istniejące Go CLI, bez dodawania kompilacji języka do CLI;
    utrzymać wersje i wyraźne oznaczenia funkcji przyszłych.

#### E4.1–E4.2 — szczegóły do zamknięcia przed kodowaniem parsera

- Dokładne reguły prefiksów (litery/myślniki, wielkość liter, zera w indeksie),
  przestrzeni nazw i kolizji. Nazwa klienta w języku musi mieć jednoznaczne
  mapowanie na obecną parę grupa/indeks i wewnętrzne ID `client/<group>/<index>`;
  sam DSL nie jest powodem do niejawnej migracji runtime ID.
- Sposób kierunkowego nadpisywania `travel`/kolejek i zakresy `defaults`
  oraz profili, żeby nie mieszać limitu endpointu ze wspólnym RX/TX LB.
- Pełny katalog aliasów właściwości, dostęp do obecnych opcji TCP i wyraźne
  rozróżnienie właściwości stałych od zmiennych. Nie gubić obecnych ustawień
  tylko dlatego, że nie wystąpiły w krótkim przykładzie języka.
- Komentarze, cudzysłowy, białe znaki/końce wierszy, literały bool/null,
  procenty, wartości ułamkowe i reguły dokładnego przeliczenia do native typów.
  Przykłady bloków używają `host { ... }`, bez JSON-owych dwukropków/przecinków.
- Zależności poleceń w jednym `at`, wielokrotne ustawienie tego samego pola,
  referencje do zasobu dodanego w tym bloku i stabilność już rozwiniętych ID.
  Konflikty nie mogą po cichu zależeć od implementacyjnej kolejności map.
- Zapis wersji języka/defaultów, rozszerzenie pliku, lokalizacja dokumentacji,
  organizacja modułu TypeScript na frontendzie i integracja edytora bez
  dublowania semantyki ani zależności kompilatora od komponentów UI.

### Epic 5: opcjonalne profile losowe — podział 2026-11-15

**Stan E5.0.1 — 2026-11-15:** wdrożono osobny kontrakt `randomness.Profile`
w Go i `RandomProfile` w TypeScript, ścisłe kodeki JSON oraz walidację dokładnych
kanonicznych dziesiętnych wartości tekstowych. Obsługiwane są constant/uniform
i jawne jednostki bazowe; 31 wspólnych przypadków sprawdza zgodność obu stron.
Kontrakt scenariusza v2 i blokada kompilacji źródłowego uniform pozostają
niezmienione do kolejnych etapów. Specyfikacja i reguły realizacji profili są
w `examples/randomness/CONTRACT.md`. Zakończono pełne testy Go/frontend,
vet, build i trzy niezależne etapy review.

**Stan E5.0.2 — 2026-11-15:** każdy run ma rejestr generatorów według pary
`resourceID/phenomenon`, z kontynuacją tego samego strumienia przy ponownym odczycie.
Routing, straty i probabilistyczne ECN są odseparowane; odczyty pomiarów nie
zużywają losowań. Dotychczasowe produkcyjne sekwencje zachowano, a nowe pary mają
wersjonowane kodowanie z długościami nazw. Raport CLI i metadane live zawierają
`randomnessModel: resource-phenomenon-v1`; dawne wyniki bez tego pola nadal można
otworzyć. Seed pozostaje dokładnie zapisany w scenariuszu. Golden vectors, testy
izolacji/obserwacji i trzy porównania CLI przed/po potwierdzają zgodność przebiegu.

**Stan E5.1.4 — 2026-11-15:** `/docs/language/uniform` jest dziesiątym rozdziałem
przewodnika, z summary, TOC, przykładami sprawdzanymi kompilatorem, diagnostyką
i odnośnikami do siedmiu źródeł rodziny w bibliotece. Leniwie ładowany wykres SVG
pokazuje analityczną gęstość [min,max), domknięty/otwarty koniec, jawny zakres osi
i stałą wartość jako punkt. CPU/travel/precyzyjne bajty pochodzą z kanonicznego .lb;
referencja stała pochodzi ze skalarnego CPU tego samego przykładu. Model podglądu
liczy etykiety osi i odwrotność szerokości dokładnie przez bigint, a współrzędne
rysunku są znormalizowane. Nie zużywa RNG ani nie przedstawia histogramu próbek.
Opis rozdziela ciągłą definicję od floor/binary64 i zaznacza brak powiązań runtime.
Przeglądarka sprawdza warianty, oba motywy, klawiaturę, mobile bez overflow,
zachowanie selekcji przy kotwicach i poprawne przewinięcie po opóźnionym lazy-load.

**Stan E5.1.3 — 2026-11-15:** deklaracje
`distribution cpu-time uniform { min 5us max 15us }` kompilują się do opcjonalnego
`fixed.randomProfiles`. Go i TypeScript sprawdzają wszystkie definicje, także
nieużywane, przed Start. Nazwane definicje są niepowiązane z polami modelu:
przechowujemy i eksportujemy je w oryginalnym scenariuszu, a ustawienia wykonania
pozostają skalarne. Inline `packet-time uniform` i `travel uniform` nadal zgłaszają
jawny błąd do integracji E5.15+. Nie zastępujemy ich po cichu stałą ani próbką.
Źródło `uniform-profile-definitions.lb` w bibliotece ma wspólny wygenerowany fixture
`examples/randomness/uniform-scenario.json`; testy TS i Go oraz przebieg CLI
sprawdzają dokładne ułamki, niezmienione ustawienia runtime i zachowanie definicji
w manifeście. Biblioteka zawiera siedem źródeł rodziny (jedno kompilowalne,
sześć wcześniejszych szkiców/błędów). Walidatory stosują wspólny korpus 31 przypadków.

**Stan E5.1.2 — 2026-11-15:** `NewIntegerSampler` przygotowuje niezmienny
sampler constant/uniform bez zużywania RNG. Całe granice mają szybką ścieżkę
uint64; ułamki używają dokładnego wspólnego mianownika i zachowują prawdopodobieństwa
po floor (np. [0.5,2.5) daje 0/1/2 z wagami 25%/50%/25%). Wynik stały nie losuje.
`NewUniformFloatSampler` jest osobnym przybliżeniem float64: sprawdza istnienie
reprezentowalnego wyniku przed Start i nie zwraca wartości poza dokładnym [min,max).
Nie dodano konwersji stałych float64. Samplery dostają RNG jawnie; granice, precyzję,
odtwarzalność i kształt rozkładu sprawdzają testy. Scenariusz v2, dotychczasowe
wartości stałe i blokada kompilacji uniform pozostają bez zmian. Sześć kanonicznych
scenariuszy inline pozostaje szkicami w bibliotece. E5.1.3 domknął kompilację
nazwanych definicji, a E5.15+ określą faktyczny moment i zakres losowania
konkretnych parametrów modelu.

**Stan E5.1.1 — 2026-11-15:** wdrożono parser/AST inline
`packet-time uniform { min 5us max 15us }`, kolorowanie i sprawdzanie parametrów.
Definicja opisuje zakres [min, max), ma wymagane min/max, zgodne jednostki
i nieujemne granice; porównanie dokładnych ułamków nie traci precyzji.
Sprawdzanie rozdziela definicję od przyszłych ograniczeń konkretnego pola
i konwersji na całe jednostki. Kompilator oraz bezpośredni FieldWriter jawnie
odrzucają jeszcze niewykonywalne deklaracje, także w nieużywanych profilach
i poleceniach czasu. Nie zmieniono JSON v2 ani wykonania backendu.
Ten krok dodał reprezentację składni po stronie języka; wspólny kontrakt i izolację
RNG domknięto osobno w E5.0.1–E5.0.2 opisanych wyżej, a samplery w E5.1.2.
Integrację definicji ze scenariuszem domknięto w E5.1.3, a dokumentację z wykresem
w E5.1.4. Powiązanie definicji z polami runtime pozostaje zakresem E5.15+.

**Uzupełnienie E5.1.1 — 2026-11-15:** osobny commit dodaje scenariusze
rozkładu jednostajnego do biblioteki frontendu, kanoniczne pliki .lb oraz testy
oczekiwanej diagnostyki. Poprawne deklaracje CPU, podróży i zmiany w czasie
pozostają szkicami; błędne warianty pokazują odwrócony zakres, niezgodne
jednostki i brak granicy. Wczytanie szkicu nie stosuje JSON, nie wysyła go
do backendu i nie uruchamia symulacji. Dotychczasowy zastosowany dokument
oraz możliwość odrzucenia edycji pozostają zachowane.

Epic następuje po E4 i przed dotychczasowym zakresem 25. Celem jest jawne
modelowanie zmiennych warunków, a nie dodanie szumu do wszystkich liczb.
Zachowujemy wariant stały jako punkt odniesienia. Żaden rozkład, w tym normalny
lub t-Studenta, nie jest z góry uznany za właściwy; konkretne rodziny i parametry
ustalamy przed wdrożeniem na podstawie zjawiska, danych oraz kosztu próbkowania.

**Zmiana podziału z 2026-11-15:** cztery commity przypadają na każdy rozkład,
a nie na całą bibliotekę. Wspólny kontrakt i RNG tworzymy raz w E5.0.
E5.1–E5.14 oznaczają rodziny rozkładów; konkretne commity mają numery
E5.N.1–E5.N.4. Dawne integracje E5.3–E5.12 otrzymują numery E5.15–E5.24,
a dawne opcje warunkowe E5.13–E5.16 otrzymują E5.25–E5.28.
Ten podział zastępuje wcześniejszą numerację całego jeszcze nierozpoczętego E5.

Wspólna podstawa, dwa osobne commity:

- **E5.0.1. Kontrakt profili, wspólna składnia i walidacja** — ustalić zapis
  wartości stałej lub definicji rozkładu, typy JSON/Go/TypeScript, jednostki,
  dziedziny i znaczenie parametrów. Zbudować wspólną strukturę parsera/AST
  i walidacji, rozszerzaną później o kolejne rodziny. Ustalić reguły ograniczania
  rozkładów, przeliczania na liczby całkowite i zachowanie na granicach;
  obcięcie rozkładu i przycinanie wyniku nie są tą samą operacją.
  Określić relację z `fixed`/`states`, moment losowania, zakres korelacji,
  pierwszeństwo zdarzeń i zachowanie po zmianie profilu. Wartości stałe
  zachowują dotychczasową semantykę. Szczegóły użycia przez dany parametr
  doprecyzowują jego commity E5.15+.
- **E5.0.2. Seed, niezależne strumienie RNG i odtwarzalność** — przygotować
  stabilne, oddzielne strumienie według zasobu i rodzaju zjawiska, niezależnie
  od przyszłych implementacji rozkładów, z testami izolacji i odtwarzalności.
  Sampler otrzymuje RNG jawnie. UI i odczyt metryk nie zużywają losowań.
  Raport zachowuje seed, definicje profili i wersję modelu próbkowania.
  Próbkę pracy w toku przechowujemy do jej końca; zmiana profilu nie losuje
  ponownie rozpoczętej obsługi lub podróży pakietu. Zmiana algorytmu LB
  nie przesuwa losowań generatora ruchu ani harmonogramu awarii; ten sam seed
  nie gwarantuje identycznej utraty konkretnych pakietów przy innym przebiegu.

Wspólny czterocommitowy schemat dla każdej rodziny E5.N:

**Stała zasada scenariuszy:** każda rodzina ma własny, nazwany zestaw scenariuszy
w bibliotece frontendu i kanonicznych plikach .lb, a testy czytają te same źródła.
Od pierwszego commita rodziny dodajemy przynajmniej przykład poprawnej deklaracji
i błędnych parametrów, z oczekiwaną diagnostyką. Kolejne etapy rozszerzają
ten zestaw o obsługiwane możliwości, zamiast odkładać scenariusze do końca.
Do czasu pełnej obsługi przykład jest jawnie oznaczonym szkicem źródła;
nie udaje wykonywalnego presetu. Po podłączeniu konkretnego parametru modelu
potrzebny jest również dedykowany scenariusz wykonywania E2E i porównanie
z wariantem stałym. Pliki, biblioteka, testy i dokumentacja korzystają z jednego
źródła; nie przechowujemy ręcznie rozjeżdżających się kopii konfiguracji.
Osobny dodatkowy commit uzupełnił pominięte scenariusze E5.1.1. W następnych
rodzinach scenariusze są częścią czterech uzgodnionych commitów, bez osobnego
piątego etapu ani zmiany numeracji.

1. **E5.N.1. Deklaracje i parametry w języku** — przed kodowaniem rodziny
   uzgodnić jej dokładne parametry, jednostki, dziedzinę i warianty ograniczeń.
   Rozszerzyć typy kontraktu, składnię, parser/AST i kolorowanie, z testami
   deklaracji, dedykowanymi scenariuszami w bibliotece i czytelnymi błędami.
   Wspólnego mechanizmu nie kopiujemy
   do osobnej implementacji parsera lub walidacji dla każdego rozkładu.
2. **E5.N.2. Sampler backendu i testy** — implementacja efektywnego generatora
   tej rodziny przyjmującego RNG z E5.0.2, testy parametrów, granic, przypadków
   szczególnych i powtarzalności oraz odpowiednie sprawdzenia rozkładu wyników.
   Metoda odrzucania z rozmowy była przykładem objaśniającym; nie narzucamy
   jednego algorytmu wszystkim rodzinom. Współdzielić rzeczywiście wspólną
   matematykę, zamiast powielać samplery.
3. **E5.N.3. Kompilacja i walidacja całej definicji** — domknąć drogę język
   → native JSON → dekodowanie i walidacja backendu przed Start. Sprawdzić
   zgodność obu walidatorów, referencje, diagnostykę oraz import/eksport.
   Rozszerzyć scenariusze rodziny o sprawdzanie wynikowego JSON i backendowej
   walidacji, gdy dany etap udostępni tę obsługę.
   Kompilator przekazuje definicję; nie losuje przyszłych realizacji.
   Każdy pośredni commit jawnie odrzuca nieobsługiwane użycie, zamiast
   ignorować deklaracje lub zmieniać po cichu wartości stałe.
4. **E5.N.4. Dokumentacja i podgląd** — intuicyjne opisy parametrów, jednostek,
   ograniczeń i błędów, sprawdzane przykłady oraz wykres odpowiedni dla rodziny:
   gęstość dla ciągłych, prawdopodobieństwa dla dyskretnych, a dla empirycznych
   reprezentacja zgodna z uzgodnionym sposobem interpolacji/dyskretyzacji.
   Profil stały pokazuje pojedynczą wartość. Zakres osi i obcięcia są jawne.
   Podgląd nie korzysta z runtime RNG i nie przedstawia losowej realizacji
   ani wyników symulacji jako przewidywalnych z samej definicji.
   Dokumentacja wskazuje również scenariusze rodziny dostępne w bibliotece.

Rodziny rozkładów, każda w czterech commitach według schematu powyżej:

| Blok | Rodzina | Ustalony kontrakt rodziny |
| --- | --- | --- |
| E5.1 | Jednostajny | Wartości z ustalonego zakresu i konwencja jego końców. |
| E5.2 | Normalny | Mean, stddev i jawne warunkowanie do nieujemnego [min,max). |
| E5.3 | Wykładniczy | Dodatnia średnia bazowa mean i warunkowanie do [min,max); nie parametr intensywności. |
| E5.4 | Gamma / Erlanga | Shape i scale; całkowity shape daje Erlanga. Jedna implementacja i jawny przedział warunkowania. |
| E5.5 | t-Studenta | Location, scale, degreesOfFreedom i [min,max); lokalizacja nie oznacza średniej. |
| E5.6 | Beta | Dodatnie alpha/beta; afiniczne skalowanie standardowej Beta na [min,max), bez dodatkowego obcięcia. |
| E5.7 | Lognormalny | Median w jednostce wyniku i bezwymiarowy logStddev; jawne [min,max). |
| E5.8 | Pareto | Pareto typu I: scale, shape i scale <= min < max; warunkowanie do skończonego przedziału. |
| E5.9 | Weibulla | Dodatnie shape/scale i jawne [min,max); transformacja przez skumulowany hazard. |
| E5.10 | Trójkątny | Min, mode, max; mode może leżeć na obu granicach, wynik pozostaje w [min,max). |
| E5.11 | Bernoulliego | Dokładne probability z [0,1], wyniki 0/1; język przyjmuje również np. 25% jako 0.25. |
| E5.12 | Poissona | Liczby zdarzeń: mean >= 0, całkowite min/max, jednostka number. Do 65536 wyników w samplerze; przybliżone masy binary64. |
| E5.13 | Dyskretny ważony | Do 4096 entries z value/weight; nieujemne wagi względne z dodatnią sumą, dokładna normalizacja wymierna. |
| E5.14 | Empiryczny | Do 4096 observations o równej masie 1/n; duplikaty zachowują częstość, bez interpolacji. Podgląd ECDF. |

Kolejność pozwala wykorzystywać wcześniejsze generatory przez kolejne rodziny.
Przykładowo samplery normalnego i Gamma są dostępne przed t-Studentem i Betą.
Nie oznacza to, że każdy rozkład pasuje do każdej właściwości modelu; zgodność
dziedziny i sens fizyczny sprawdzamy przy podłączaniu opcji. Docelowe podstawy
obejmują 2 commity E5.0 i 56 commitów rodzin E5.1–E5.14.

<!-- E5-family-library-status -->
**Realizacja E5.2–E5.14 (2026-11-16): ukończona i wypchnięta.**
Wykonano 52 commity rodzin oraz jeden podział pakietów i dwie poprawki tabeli
po przeglądzie w przeglądarce: łącznie 55 commitów, od f6d5ff4 do 2c0a534.
Każdy etap przeszedł niezależny review poprawności, osobny code-quality review,
poprawki i końcowy review przed commitem.

Każda rodzina przechodzi cztery osobne commity i pełny cykl review.
Samplery mają osobne pakiety w `simulator/randomness`; wspólne są kontrakt,
źródło RNG, matematyka numeryczna i fabryka. Zewnętrzne testy rodzin są
w `tests/behavior/unit`, prywatne testy matematyki pozostają przy implementacji.
Definicje są zapisywane w `fixed.randomProfiles` i zachowywane w raportach;
sampler dostaje RNG jawnie, a kompilacja i podgląd nie losują realizacji.
Powiązania z CPU, ruchem i siecią pozostają zakresem E5.15+.

**Końcowa weryfikacja biblioteki (2026-11-16):** pełne `go test ./...`
i `go vet ./...`, 725/725 testów frontendu bez pominięć, TypeScript, lint i build.
13 źródeł daje dokładnie oczekiwane konfiguracje natywne i raporty CLI;
wszystkie 27 kanonicznych profili przygotowano i sprawdzono z powtarzalnym seedem.
Wyniki 13 skalarnych przebiegów są identyczne poza WallTime — niepodpięte
definicje nie zmieniają wykonania. Podglądy: 18 PDF, 7 PMF i 2 ECDF.
Przegląd produkcyjnego frontendu objął 13 stron, wszystkie 27 wyborów wykresów,
cztery strony na szerokości 390 px oraz poprawioną tabelę ECDF. Brak wyjątków
JS i poziomego przepełnienia strony. Flow biblioteka → kompilacja → walidacja
HTTP 200 → Start HTTP 202 → zakończenie po 2 s wirtualnych → Results przeszedł.
To weryfikacja implementacji biblioteki, a nie walidacja naukowej dokładności modeli.
Artefakty sprawdzeń: `.repo-backups/e5-final-*`; dokument planu pozostaje ignorowany.

Integracje parametrów po wspólnej bazie i rodzinach rozkładów:

Każdy poniższy punkt E5.15–E5.28 jest osobnym zakresem obejmującym wykonanie,
konfigurację i walidację po obu stronach, składnię E4, pełny JSON, podgląd
konfiguracji oraz Results/eksporty E3, przykład, dokumentację i testy.
Moment próbkowania określamy dla danej opcji. Próbki zależne od przyszłych
pakietów powstają w DES; skończone harmonogramy zewnętrzne można przygotować
przed Start. Osobny panel chaosu pozostaje dalszym rozszerzeniem.

**Stan 2026-11-19:** E5.15–E5.27 wdrożono i zapisano w 13 osobnych commitach.
E5.28 jest jawnie odłożony. Integracje obejmują backend, język i walidację
frontendową, podgląd topologii, Results/eksporty, dokumentację i przykłady.
Każdy nowy proces ma oddzielny strumień RNG zasobu/zjawiska; odczyt metryk
ani podgląd nie pobierają próbek. Przy tym samym timestampie obowiązuje
kolejność: atomowa zmiana konfiguracji → granica fazy zasobu → praca pakietów.
Praca już rozpoczęta i zaplanowane przyjście zachowują ustalony termin.
Losowa dostępność backendu nie zastępuje health checków ani nie powiadamia
bezpośrednio klienta. Benchmarki i optymalizacje pozostają w E9.

Weryfikacja bloku: niezależny code review → poprawki → code-quality review
→ poprawki → końcowy niezależny review. Pełne `go test ./...` i `go vet ./...`,
776 testów frontendu, TypeScript, ESLint i build przeszły. Dwanaście nowych
przykładów zakończyło pełny przebieg CLI; powtórzenie tego samego seeda odtwarza
cały wynik poza czasem rzeczywistym wykonania. Testy sprawdzają też zgodność
źródła biblioteki z kanonicznym `.lb` i JSON. Smoke w przeglądarce obejmuje
kompilację, planowaną/live topologię, zmianę dostępności CPU, zapis Results
i eksport JSON. Artefakty: `.repo-backups/e5-functional-1795116816009/`
oraz `.repo-backups/e5-final-frontend-tests.log`.

15. **E5.15. Losowy czas obsługi pakietu przez CPU — wdrożony, commit `05d3388`** — profil kosztu dla LB
   i backendów, próbka dla rozpoczynanej pracy; czas oczekiwania w FIFO nadal
   wynika z modelu. Stały koszt równy zero zachowuje dotychczasowy bypass.
   Koszt zależny od rodzaju lub rozmiaru pakietu wymaga jawnego uzasadnienia
   przy doprecyzowaniu profilu, bez budowania pełnego stosu kernela.

   Stan 2026-11-16: host wybiera `packetProcessingTimeProfile` z
   `fixed.randomProfiles`, wyłącznie z jednostką nanoseconds i bez równoczesnego
   skalarnego kosztu. Język obsługuje `packet-time use cpu-time` oraz definicję
   inline. Sampler przygotowuje walidacja przed Start; plan przechowuje go
   niezmiennie. Każdy host losuje z osobnego strumienia `cpu-processing` dopiero
   przy rozpoczęciu obsługi, raz na pakiet. Praca w toku zachowuje termin, kolejka
   korzysta z aktualnego profilu. Skalarne 0ns zachowuje bypass; profil z próbką
   0ns nadal respektuje rdzenie i skończoną kolejkę. Topologia, Results i eksporty
   zachowują nazwę profilu. Przykład: `random-cpu-cost` w bibliotece i
   `examples/language/distributions/random-cpu-cost.{lb,json}`.
   Pełne testy Go/vet, 747 testów frontendu, lint/build i trzy etapy review
   przeszły. Cztery stare przebiegi CLI mają identyczny cały wynik poza WallTime;
   wariant profilu stałego odtwarza koszt skalarny, seed odtwarza losowy przebieg.
   Artefakty smoke/porównań: `.repo-backups/e515-validation/`.
16. **E5.16. Losowe odstępy przyjść klientów** — proces przyjść nowych połączeń
   zamiast wyłącznie stałego `ClientGap`, z jawną intensywnością i korelacją
   przyjść; zachować budżet narodzin grupy, stabilne ID i ograniczenie czasu.
17. **E5.17. Losowy rozmiar transferu** — losować całkowitą liczbę bajtów raz
   na połączenie, z możliwością populacji krótkich i długich strumieni;
   segmentacja i ostatni krótszy segment nadal wynikają z TCP/MSS.
18. **E5.18. Losowe przerwy źródła danych** — odstępy dostępności nowych danych
   oraz jawne okresy aktywności i ciszy źródła; nie zastępować nimi ograniczeń
   TCP. Retransmisja nie pobiera ponownie danych ani kolejnej próbki przerwy.
19. **E5.19. Jitter ścieżki** — dodatkowy czas podróży z ustaloną korelacją
   czasową; obejmuje wyłącznie efekty spoza już modelowanych kolejek i CPU.
   Jawnie ustalić możliwość zmiany kolejności pakietów przez zmienny delay.
20. **E5.20. Losowy profil początkowy endpointu lub ścieżki** — wybór bazowej
   klasy warunków raz na zasób, np. klienta z określonym profilem łącza;
   ustalić zależności między kierunkami. Ta opcja opisuje różnice populacji,
   a nie kolejne losowanie jittera albo dostępności zasobu w czasie.
21. **E5.21. Zmienna zewnętrzna dostępność CPU** — losowe okresy ograniczonej
   dostępności rdzeni lub mocy obsługi, reprezentujące niezależne zajęcie hosta;
   odrębnie od kosztu pojedynczego pakietu i oczekiwania w kolejce CPU.
22. **E5.22. Zmienne dostępne pasmo** — losowe okresy zmiany efektywnej
    przepustowości wskazanej ścieżki; fizyczna szybkość łącza może pozostać
    stała. Określić regułę dla transmisji już rozpoczętej i nie liczyć ponownie
    wpływu tego samego ruchu w tle jako osobnej redukcji pasma.
23. **E5.23. Skorelowane straty i serie strat** — rozszerzyć istniejący model
    niezależnych strat o okresy dobrego/złego stanu ścieżki lub jawne serie;
    ustalić rozkład długości okresów/serii. Niezależne losowanie nowego `p`
    przy każdym pakiecie nie stanowi samo w sobie modelu serii strat.
    Dropy z przepełnienia i ECN nadal wynikają z rzeczywistych kolejek/polityk.
24. **E5.24. Losowe awarie i powroty backendów** — czas do awarii i długość
    niedostępności jako jeden proces dostępności, z możliwością wspólnego
    incydentu; wykorzystać istniejącą fizyczną dostępność. Nie powiadamiać
    bezpośrednio klientów ani nie losować zdrowia obserwowanego przez LB.

Dodatkowe opcje: E5.25–E5.27 zaakceptowano i wdrożono w tym samym lokalnym
bloku. E5.28 pozostaje odłożony:

25. **E5.25. Okresy bezczynności zestawionego połączenia** — czas utrzymywania
    otwartego połączenia bez nowych danych, służący badaniu mapowań i timeoutów;
    nie dublować przerw źródła z E5.18 ani nie losować całkowitego czasu transferu.
26. **E5.26. Losowe zniknięcie klienta** — czas zewnętrznego przerwania działania
    lokalnego endpointu; zdalne TCP i mapowania LB nadal wygasają niezależnie.
27. **E5.27. Duplikacja pakietów** — opcjonalny proces tworzenia kopii z jawnym
    miejscem duplikacji i kosztem kopii; zachować oryginalne SEQ i rozliczanie
    unikalnego payloadu. Nie dodawać drugiego modelu reorderingu bez potrzeby.
28. **E5.28. Losowy profil TCP połączenia — odłożony, poza wykonanym zakresem** — wybór raz na połączenie spośród
    jawnie zdefiniowanych profili endpointów, np. MSS, bufora i algorytmu CC;
    wymaga doprecyzowania granicy między obecnym globalnym `fixed.tcp`
    i populacją endpointów. Nie losować tych ustawień przy każdym pakiecie.

**Granice modelu:** nie dodajemy niezależnych rozkładów dla oczekiwania
w modelowanych kolejkach, ich przepełnienia, RTT/SRTT, adaptacyjnego RTO,
bieżących okien TCP, faktycznego tempa wysyłania, czasu zakończenia transferu,
throughputu ani percentyli. Są wynikami mechanizmów i losowych wejść.
Nie dodajemy modelu aplikacji L7. Losowanie odpowiedzi health checka nie należy
do E5; najpierw zakres 25 musi podłączyć proby do rzeczywistych zasobów modelu.
Podgląd planowanej topologii pokazuje deklarowane profile i zakresy, bez zużycia
runtime RNG i bez przedstawiania losowych realizacji jako pewnego wyniku.

### Epic 6: więcej algorytmów load balancingu — podział na commity 2026-11-21

Cel: rozszerzyć wybór backendu poza obecne Round Robin i Random oraz porównać
zachowanie algorytmów przy tych samych zasobach i ruchu. To wybór backendu dla
nowego przepływu, odrębny od polityki kolejkowania pakietów i TCP congestion control.
Cały uzgodniony zestaw algorytmów E6 realizujemy przed rozpoczęciem E7.
E6.1 i E6.2 są blokami mniejszych commitów, rozpisanych poniżej. E6.3–E6.13
zachowują numerację i każdy z tych zakresów ma jeden commit. Łącznie: 25 commitów.

1. **E6.1. Wspólne dane wyboru** — udostępnić wagę backendu, stabilne ID, klucz
   źródła/przepływu i liczniki mapowań LB. Ustalić, które stany wliczamy do
   obciążenia, reguły remisów i zachowanie przy braku dostępnego kandydata.
   Rezerwację uwzględniać już przy wyborze, także przed zakończeniem handshake.
   Wprowadzić politykę `manual`, domyślną wagę 1 i zakres [0,1]; pominięcie wagi
   nie jest błędem i każdy taki backend otrzymuje 1.
2. **E6.2. Polityka wag `capacity`** — osobny blok wyliczający wagi bazowe
   z zadeklarowanych zasobów backendu. Obejmuje wzór i jego założenia, JSON/DSL,
   walidację, prezentację wyliczonych wag, ostrzeżenie o ignorowanych wagach,
   okno potwierdzenia przy kompilacji, dokumentację, testy i scenariusz biblioteki.
   Szczegółowa semantyka poniżej; ten blok nie implementuje kontrolera E7.
3. **E6.3. Weighted Round Robin** — ważony podział nowych połączeń według
   efektywnych wag dostarczonych przez wybraną politykę.

   **Stan 2026-11-22:** wdrożono; commit `5b167fc`. Smooth WRR: JSON `weightedRoundRobin`, DSL
   `algo wrr`, CLI, telemetria i Results. Używa ułamkowych wag bez kwantyzacji
   i RNG; remisy rozstrzyga kolejność kandydatów. Zmiana dodatnich wag lub
   dopuszczonego składu zaczyna nowy cykl, pozostałe zmiany zachowują kredyt.
   Istniejące mapowania pozostają przypięte. Dwa presety manual/capacity mają
   kanoniczne .lb/JSON; testy i UI potwierdziły 12 ukończonych transferów oraz
   podział 3:9:0 / 3:9. Pełne Go/vet, 834 testy frontendu, TypeScript/lint/build
   i trzy niezależne review przeszły. Osobny eksport przygotowanego commita
   przeszedł 828 testów bez zależności od wcześniejszych lokalnych zmian docs.
4. **E6.4. Least Connections** — wybór backendu z najmniejszą liczbą mapowań
   znanych LB, z uwzględnieniem rezerwacji przed zakończeniem handshake.

   **Stan 2026-11-22:** wdrożono; commit `aa0668b`. JSON/CLI `leastConnections`, DSL
   `algo lc`, telemetria, Results i dokumentacja z nieruchomą topologią.
   Porównuje liczniki mapowań LB, także half-open i closing; rezerwacja powstaje
   przed odpowiedzią backendu i znika przy zwykłym sprzątaniu mapowania.
   Remisy rozstrzyga kolejność kandydatów; dodatnie proporcje wag są ignorowane,
   efektywne zero i pełny backend wykluczają nowe przypisanie. Istniejące trasy
   pozostają przypięte. Przykład docs potwierdził 6:6 dla 12 klientów.
   Osobny preset `least-connections-reuse` potwierdził 8 udanych transferów:
   1 do A, 7 do B, dzięki ponownemu wykorzystaniu miejsca po sprzątaniu mapowań.
   Pełne Go/vet, 850 testów frontendu, TypeScript/lint/build i trzy niezależne
   review przeszły; UI potwierdził wpis biblioteki oraz statyczną topologię LC.
5. **E6.5. Weighted Least Connections** — wybór według liczby mapowań
   względem wagi backendu, korzystający ze wspólnych liczników z E6.1.

   **Stan 2026-11-22:** wdrożono; commit `9d9e1c5`. JSON/CLI `weightedLeastConnections`,
   DSL `algo wlc`, telemetria i Results. Wybiera minimum `mapowania / efektywna
   waga`, z kolejnością kandydatów jako remisem. Porównanie przez mnożenie krzyżowe
   unika dzielenia przez bardzo małe dodatnie wagi; zero i pełny backend wykluczają
   nowe przypisanie. Używa mapowań LB (także handshake i closing), bez własnych
   liczników i bez mutexów. Istniejące trasy pozostają przypięte; nowe wybory
   uwzględniają aktualne wagi manual/capacity także po zmianach na osi czasu.
   Przykład dokumentacyjny potwierdził 3:9 dla 12 klientów przy wagach 0,25/0,75.
   Osobny preset `weighted-least-connections-manual` potwierdził 12 udanych
   transferów i 3000/9000/0 B przy wagach 0,25/0,75/0.
   856 testów frontendu, TypeScript/lint/build oraz Go/vet przeszły. Pierwszy pełny
   przebieg Go zgłosił przejściowy błąd w niezmienianym `internal/live`; ponowienie
   tego pakietu i całego zestawu przeszło bez zmiany kodu. Wartości dokumentacji
   potwierdzono dwoma natywnymi przebiegami na algorytm. UI potwierdził bibliotekę
   i statyczny przykład WLC; review poprawności, jakości i końcowe bez uwag.
6. **E6.6. Power of Two Choices** — losowanie dwóch dostępnych kandydatów
   i wybór mniej obciążonego, z osobnym strumieniem RNG i ustalonym remisem.

   **Stan 2026-11-22:** wdrożono; commit `517e4ff`. JSON/CLI `powerOfTwoChoices`, DSL
   `algo p2c`, telemetria, Results, dokumentacja ze statyczną topologią i tabelą.
   Losuje dwóch różnych dopuszczonych kandydatów bez zwracania, porównuje liczbę
   mapowań LB i przy remisie wybiera pierwszego wylosowanego. Dodatnie proporcje
   wag są ignorowane; zero i pełny backend wykluczają nowe przypisanie. Jeden
   kandydat nie wymaga losowania; brak kandydatów nie zużywa losowości.
   Osobny strumień `algorithm/power-of-two-choices`/`selection` jest zachowany
   przy przełączaniu algorytmu. Nie przesuwa losowań Random, ruchu ani strat.
   Istniejące trasy pozostają przypięte; porównanie dotyczy tylko wylosowanej pary,
   więc nie musi wskazać globalnie najmniej obciążonego backendu.
   Przykład docs potwierdził 6:6 przy dwóch backendach. Osobny preset
   `power-of-two-choices-pool` dla seedu 53 potwierdził 24 udane transfery i podział
   6:6:6:6:0 przy wagach 1/0,5/0,25/1/0; to wynik tego scenariusza, nie gwarancja
   idealnego podziału dla dowolnego seedu i obciążenia.
   Pełne Go/vet, 862 testy frontendu, TypeScript/lint/build przeszły. Wszystkie
   sześć przykładów docs potwierdzono dwoma natywnymi przebiegami na algorytm.
   UI potwierdził statyczną topologię i bibliotekę. Review poprawności, jakości i końcowe
   bez uwag; testy obejmują także wybranie nieglobalnego minimum w próbce pary.
7. **E6.7. Source Hashing** — stabilny wybór na podstawie źródłowego IP,
   z jawną regułą dla niedostępnego backendu.

   **Stan 2026-11-22:** wdrożono; commit `3754b61`. JSON/CLI `sourceHashing`, DSL `algo sh`.
   FNV-1a64 haszuje długości i UTF-8 `source-v1` oraz kanoniczne IP po Unmap;
   dodatni skład sortowany po ID, modulo i przejście do następnego ID przy limicie.
   Brak RNG, dodatnie proporcje wag ignorowane; istniejące mapowania przypięte.
   Zmiana składu może przemapować wiele nowych źródeł; to nie consistent hashing.
   Docs potwierdzone natywnie 6:6; preset 12 transferów 5:5:2:0.
   Pełne Go/vet, 868 testów frontendu, TypeScript/lint/build przeszły.
8. **E6.8. Flow Hashing** — osobny wariant wyboru na podstawie 5-tuple;
   różne połączenia jednego klienta mogą trafić do różnych backendów.

   **Stan 2026-11-22:** wdrożono; commit `8ee3876`. JSON/CLI `flowHashing`, DSL `algo fh`.
   `flow-v1`, kanoniczne IP, porty dziesiętne, logiczny cel i protokół są
   długościowo kodowane i haszowane FNV-1a64 z końcowym mieszaniem 64-bitowym.
   Mieszanie zapobiega kolapsowi dolnych bitów dla kolejnych skorelowanych IP/portów.
   Zachowuje sortowanie ID, fallback przy limicie i przypięcie istniejących mapowań.
   Nie zmienia hasha Source Hashing. Docs: 7:5 transferów, 70/50 kB; preset:
   12 udanych transferów 2:5:5:0. 874 testy frontendu, TS/lint/build przeszły.
9. **E6.9. Consistent Hashing** — pierścień ze stabilnymi ID backendów
   i węzłami wirtualnymi; sprawdzić zmianę przypisań nowych kluczy po zmianie składu.

   **Stan 2026-11-22:** wdrożono; commit `52d51a9`. JSON/CLI `consistentHashing`, DSL
   `algo ch` i `hash-virtual-nodes`, JSON `hashVirtualNodes` (nullable).
   Domyślnie 128, zakres 1–1024, limit 2 mln punktów na stan przed Startem.
   Pierścień cached po ID i parametrze; lookup po 5-tuple i zgodny fallback.
   Aktywna zmiana parametru wymienia selektor, uśpiona zmiana zachowuje cykl
   pozostałych algorytmów. Mapowania istniejących połączeń pozostają przypięte.
   Docs: 9:3; preset z dodaniem i drainem backendu: 12 udanych transferów
   4:3:3:0:2. Go/vet, 882 testy frontendu, TS/lint/build oraz UI przeszły.
10. **E6.10. Maglev** — osobny algorytm z deterministyczną tablicą wyboru,
   konfigurowalnym rozmiarem i obsługą zmian składu backendów.

   **Stan 2026-11-22:** wdrożono; commit `f7ada7a`. JSON/CLI i DSL `maglev`, parametr
   `maglevTableSize` / `maglev-table-size`: prime 17–65537, domyślnie 65537;
   liczba zadeklarowanych backendów nie może przekroczyć rozmiaru aktywnej tablicy.
   Budowa według publikacji Maglev §3.4, stabilne ID i własne mieszane hashe;
   brak obietnicy zgodności bitowej. Cache po składzie i rozmiarze, nie licznikach.
   Fallback przy pełnym backendzie skanuje tablicę jako polityka symulatora.
   Zmiana składu może przenosić także nowe klucze między pozostałymi backendami;
   nie stosujemy gwarancji pierścienia. Istniejące mapowania przypięte.
   Docs: 5:7; preset add/drain: 12 udanych transferów 4:2:5:0:1.
   890 testów frontendu, TS/lint/build i przeglądarka przeszły.
11. **E6.11. Shortest Expected Delay (SED)** — wybór minimum
    `(liczba mapowań + 1) / waga`; heurystyka, nie pomiar kolejki CPU.

   **Stan 2026-11-22:** wdrożono; commit `8194cd4`. JSON/CLI `shortestExpectedDelay`, DSL
   `algo sed`; bez nowych parametrów. Dodanie następnego mapowania następuje po
   konwersji licznika, bez przepełnienia uint32; proporcje porównywane krzyżowo.
   Korzysta z mapowań i manual/capacity, zero/full wykluczone, stare trasy przypięte.
   Docs 3:9; preset 18 udanych transferów 3:9:6:0. Go/vet, 896 testów frontendu,
   TS/lint/build, natywne przykłady i przeglądarka przeszły.
12. **E6.12. Never Queue (NQ)** — najpierw backend bez mapowań,
    a przy braku takiego kandydata wybór przez SED z E6.11.

   **Stan 2026-11-22:** wdrożono; commit `348679f`. JSON/CLI `neverQueue`, DSL `algo nq`.
   Pierwszy dopuszczony backend bez mapowań dostaje nowe połączenie; gdy wszystkie
   mają mapowania, wybór delegowany do wspólnego SED, bez duplikacji wzoru.
   Rezerwacja przy SYN działa od razu, istniejące trasy przypięte. Nazwa nie daje
   gwarancji pustych kolejek CPU ani łączy. Docs: 3:9, preset: 12 udanych transferów
   2:6:4:0. Pełne Go/vet, 902 testy frontendu, TS/lint/build i natywne pomiary przeszły.
13. **E6.13. Porównania** — scenariusze z równymi i różnymi backendami, burstem oraz
   zmianą składu i wag. Sprawdzać podział mapowań, powodzenie transferów,
   goodput i obciążenie modelowanych zasobów. Benchmarki kosztu wykonania
   algorytmów w symulatorze należą do E9.

   **Ukończone — 2026-11-23, commit `0e5d7be`:** trzy nowe presety `routing-weighted-backends`,
   `routing-capacity-backends` i `routing-weight-transition`, dostępne w bibliotece
   frontendu oraz jako pary `.lb`/JSON w `examples/comparisons`. Macierz 3 scenariusze
   × 12 algorytmów × 3 seedy daje 108 przebiegów. Wyniki i definicje miar są w
   `examples/comparisons/verified-results.json`, a instrukcja w sąsiednim README.
   Testy wszystkich 12 algorytmów sprawdzają zachowanie istniejących tras po zmianie
   dodatnich wag i po wyzerowaniu wagi backendu; nowe połączenia respektują wykluczenia.
   WRR dla kolejnych kohort daje 24:72:0 → 72:24:0 → 72:0:24; wszystkie 288 transferów
   kończy się przed horyzontem 4 s. Dla nierównych CPU RR przydziela 48:48:0 i kończy
   50/96 transferów, WRR 24:72:0 i 91/96. Pozostałe transfery są w toku, nie nieudane.
   Koszt CPU 2 ms/pakiet jest syntetycznym obciążeniem, nie kalibracją sprzętu.

   Równe backendy, burst i zmiany składu pokrywają wcześniej uruchomione scenariusze
   `lvs-gridftp-burst-scaleout`, `ipvs-rolling-update` i `knapsacklb-noisy-neighbor`:
   36 przebiegów przy seedzie 2333, z osobnym zapisem pochodzenia w
   `examples/comparisons/real-scenario-results.json`. Nowy `scripts/compare-routing.mjs`
   odtwarza zarówno domyślne 108 przebiegów, jak i wybrane real scenarios przez
   `--cases`; używa istniejącego Go CLI, bez drugiego silnika. Losowania są sparowane
   seedami. Goodput i wykorzystanie zasobów odnoszą się do czasu wirtualnego;
   nie jest to benchmark kosztu wykonania ani walidacja na prawdziwym IPVS.
   Dokumentacja `/docs/language/routing-comparisons` wyjaśnia interpretację wyników.
   Pełne testy Go i vet, 938 testów frontendu, TS, lint i build przeszły. W przeglądarce
   sprawdzono ładowanie trzech presetów, suwak stanów wag, linki dokumentacji i przebieg
   capacity z podziałem 24:72:0. Ponowne 108 przebiegów po poprawkach czytelności runnera
   dało identyczne dane wynikowe; dodatkowe 12 przebiegów rolling replacement potwierdziło
   działanie wyboru istniejącego scenariusza przez `--cases` na aktualnym buildzie.
   Niezależne code review, code-quality review i final code review zakończone.
   Po uwagach poprawiono czytelność runnera i tabelę oczekiwań kohort; końcowy review
   nie znalazł istotnych problemów. Kolejny zakres: E7, bez przenoszenia optymalizacji z E9.
   Osobny commit `6291b3e` poprawia przyciski po udanym zakończeniu: zamiast Stop
   pokazujemy stan zapisu Results i lokalne ponowienie po błędzie, bez komendy Stop.
   Autozapis zachowany; 940 testów frontendu, TS/lint/build i browser flow przeszły.

**Dodatkowy scenariusz przed E7 — 2026-11-23, lokalnie bez commita:**
`l4-endurance-day`, w Real scenarios jako „L4 endurance: 24-hour operating cycle”.
24 h wirtualne, 30 stanów, 32 grupy i 28 840 klientów; oferowane 1 470 626 529 280 B
(około 1,338 TiB). Długie kohorty co godzinę, osiem burstów, krótkie połączenia,
scale-out, drain/wymiana, ograniczenie LB, cisza i powrót zasobów. Awaria backendu
w 18:15–18:25 trafia w trwający transfer kohorty z 18:00. Od 23:00 bez nowych
klientów, ostatnia godzina służy wygaszaniu pracy. WRR/capacity, CPU 0 ns,
NewReno/SACK/MSS 1460, bez losowej straty, idle 180 s wobec maksimum RTO 60 s.
Speed 0, publikacja UI co 1 s rzeczywistą, limit 50 mld zdarzeń.
Konfiguracja i guide są w `examples/reference` oraz `/docs/real-scenarios/l4-endurance-day`.
Trzy niezależne piloty po 60 s wirtualnych potwierdziły różnicę ruchu bazowego,
ograniczonego LB i ciszy; zapis w `examples/reference/measurements/l4-endurance-day-pilot.json`.
To próbki z wybranymi zasobami i nowymi klientami, bez wcześniejszej historii,
nie checkpointy pełnej doby. Test z 32 klientami po 4 KiB przeszedł całą oś czasu.
Pełnego obciążenia 24 h ani wycieków pamięci jeszcze nie mierzono. W E9 odróżnić
retencję historycznych klientów/łączy od aktywnych kolejek/timerów i sprawdzić
heap po GC oraz po zwolnieniu świata. Ciężki preset nie trafia do rutynowych
pełnych przebiegów CI ani domyślnej macierzy porównań algorytmów.
Sprawdzenia: 945 testów frontendu, pełne Go/vet, TS/lint/build, wczytanie presetu,
backendowa walidacja i slider 30 stanów w przeglądarce. Niezależne code review,
code-quality review i final review zakończone; po uwagach przesunięto awarię
na aktywne transfery i doprecyzowano test sukcesów małego przebiegu.

**E6.1 — wspólne podstawy i wagi ręczne: 6 commitów**

1. **E6.1.1. Kontekst wyboru i kandydaci** — rozszerzyć istniejące API o stabilne
   ID oraz klucz nowego przepływu. Wykorzystać obecne liczniki mapowań i rezerwację
   przed handshake; nie tworzyć drugiego modelu liczenia połączeń. Ustalić remisy
   i brak kandydatów. RR/Random zachowują dotychczasowe wybory.

   **Stan 2026-11-21:** wdrożono i zatwierdzono przez autora; commit `cd11a88`.
   `SelectionContext.FlowKey` przekazuje istniejące 5-tuple, `Candidate.ID`
   identyfikuje backend niezależnie od pozycji po filtrowaniu. Kolejność
   rejestracji, wybory i losowania RR/Random oraz rezerwacje mapowań zachowano.
   Pełne testy Go, vet, niezależny code review, code-quality review i końcowy
   niezależny review przeszły. Commit zapisano po review autora, bez pushowania.

2. **E6.1.2. Wewnętrzny model wag `manual`** — reprezentacja [0,1], domyślna 1,
   rozdzielenie wagi zadeklarowanej i zastosowanej oraz reguła 0 dla nowych
   przydziałów. Sprawdzić kandydatów bez zmiany istniejących przypisań;
   publiczne pola scenariusza jeszcze nie są wystawiane.

   **Stan 2026-11-21:** wdrożono i zatwierdzono przez autora; commit `938a336`.
   `algorithms.Weight` sprawdza skończoną wartość [0,1]; pominięcie rozwiązuje
   do 1, a jawne 0 pozostaje zerem. LB przechowuje osobno deklarację i wagę
   efektywną, przekazuje tę drugą w `Candidate.Weight` i odrzuca zerowe wagi
   wyłącznie przy nowym wyborze. Setter `SetBackendManualWeight` nie zmienia
   istniejących mapowań. Nowe wagi nie pochodzą ze starego pola `Server.Weight`,
   używanego wyłącznie przez nieużywany obecnie `Score()`. Publiczny JSON/DSL
   i proporcjonalne algorytmy pozostają kolejnymi etapami. Pełne testy Go, vet,
   niezależny code review, code-quality review i końcowy review przeszły.

3. **E6.1.3. Kontrakt JSON i oś czasu** — wystawić `manual` i opcjonalną wagę,
   walidować cały scenariusz przed Start oraz przygotować i atomowo stosować
   zmiany wag. W tym samym commicie dodać minimalną zgodną obsługę typów,
   dekodowania i walidacji frontendu/Results, aby nowe odpowiedzi backendu
   były od razu poprawnie odczytywane. Zachować informację o jawnej deklaracji.

   **Stan 2026-11-21:** wdrożono i zatwierdzono przez autora; commit `6f36f5c`.
   Opcjonalne `fixed.weights.policy` przyjmuje obecnie tylko `manual`; pominięty
   lub null blok wybiera manual. Opcjonalne `backend.weight` jest skończoną
   liczbą [0,1]; pominięcie/null rozwiązuje do 1 bez jawnej deklaracji. Każdy
   pełny stan rozwiązuje domyślne wartości od nowa. Normalized przechowuje
   `weight` i `weightDeclared`, a diff wykrywa także zmianę samej deklaracji.
   Wagi początkowe, dodawanych backendów i późniejsze edycje są przygotowane
   przed Start i stosowane w atomowym zdarzeniu konfiguracji. Istniejące
   przypisania oraz stan selektora pozostają zachowane. JSON, HTTP, CLI
   i frontend/Results zachowują nowe pola; DSL i prezentacja są następnymi etapami.
   Pełne testy Go, vet, 781 testów frontendu, TypeScript, lint i produkcyjny build
   przeszły. Code review bez znalezisk; uproszczenia testów z code-quality review
   wprowadzono i sprawdzono. Końcowy niezależny review bez znalezisk.

4. **E6.1.4. Składnia języka** — deklarowanie polityki i wag, wartości domyślne,
   zmiany backendów w `at`, diagnostyka i zgodność kompilacji z natywnym JSON.
   Uzupełnić krótką referencję składni i jej przykłady.

   **Stan 2026-11-21:** wdrożono; commit `3ad2f44`. `weights manual`, backendowe
   `weight 0..1` oraz reset `weight null` działają w deklaracjach, bulk i `at`.
   Dodano diagnostykę, highlighting i krótką referencję. 786 testów frontendu,
   TypeScript i lint przeszły; code review, code quality i final review bez znalezisk.

5. **E6.1.5. Prezentacja wag** — pokazać politykę, wagi zadeklarowane i zastosowane
   w planned/live topology oraz Results, z zachowaniem ich w JSON/XLSX.
   Publikację nowych metryk wprowadzać razem z ich poprawnym odczytem w UI.

   **Stan 2026-11-21:** wdrożono; commit `44be704`. Planned/live topology
   oraz Results pokazują politykę i `routingWeight` (declared, explicit, effective).
   Wagi live pochodzą z `balancer.BackendView`, nie z legacy `Server.Weight`.
   Zmiana wag tworzy nową rewizję; stare definicje i archiwa pozostają poprawne.
   JSON i XLSX zachowują pola. Pełne Go/vet, 790 testów frontendu, tsc/lint
   i cały cykl trzech review przeszły; drobną sugestię układu pól wprowadzono.

6. **E6.1.6. Dokumentacja i scenariusze `manual`** — czytelny opis znaczenia wag
   oraz przypadki: pominięta waga daje 1, jawne 0, wartości ułamkowe i zmiana
   w czasie. Dodać kanoniczne pliki, bibliotekę i sprawdzenie całej ścieżki.
   Proporcje ruchu testować dopiero dla algorytmu, który respektuje wagi.

   **Stan 2026-11-21:** wdrożono; commit `72a743f`. Dwa presety po 180 s,
   kanoniczne .lb/JSON oraz testy zgodności 1:1 i przebiegów TCP z wagą zero
   i zamianą wag bez przenoszenia istniejących połączeń. Dokumentacja wyjaśnia
   default/explicit 1, zero, ułamki i reset. Historyczne 37 presetów zachowano.
   Pełne Go, 794 testy frontendu, tsc/lint i trzy review przeszły.

**E6.2 — polityka `capacity`: 8 commitów**

1. **E6.2.1. Specyfikacja wzoru** — uzgodnić wejścia, jednostki, referencyjny
   rozmiar pakietu, koszt odpowiedzi, normalizację i przypadki graniczne.
   Określić, czy koszt profilu oznacza E[X], E[floor(X)] czy jawne przybliżenie,
   oraz jego dokładność. Dokumentować różnicę względem IPVS. Bez publicznej
   opcji `capacity` przed działającą implementacją.

   **Stan 2026-11-21:** specyfikacja wdrożona w `docs/capacity-weights.md`;
   commit `396d4e5`. CPU i oba kierunki łączy przeliczane na pełne segmenty/s,
   z referencją MSS+40 B i 40 B ACK. Podsumowania dotyczą E[floor(X)] bez RNG.
   Tolerancja 0,5 jednostki lub 0,01%, limit 131072 kwantyli; uwzględniać błąd
   siatki 2^52 i konwersji. Ustalono granice modelu i przypadki degeneracji.
   Dokument przeszedł trzy review; poprawiono opis błędu skończonej siatki.

2. **E6.2.2. Podsumowania prostych i dyskretnych profili** — przygotować minimalny
   wspólny mechanizm deterministycznego kosztu, obsługę wartości stałych,
   uniform i rodzin dyskretnych, z testami na znanych przykładach. Nie losować
   próbek ani nie zmieniać istniejących samplerów runtime.

   **Stan 2026-11-21:** wdrożono; commit `7f89723`. `randomness/summary.Integer`
   zwraca Mean, AbsoluteError i Method dla constant/uniform/weighted/empirical,
   Bernoulli oraz ograniczonego Poissona. Dokładne wzory korzystają z big.Rat;
   Poisson podsumowuje istniejącą tabelę CDF bez zmiany Sample i losowań.
   Uwzględniono konwersję, siatkę midpoint i zaokrąglanie progu; fabryka zachowuje
   nil interface przy błędzie. Testy randomness, vet i trzy review przeszły.

3. **E6.2.3. Podsumowania pozostałych profili ciągłych** — obsłużyć ograniczone
   lub obcięte rozkłady zgodnie ze specyfikacją, z testami granic i dokładności.
   Nie traktować parametru `mean` jako automatycznie poprawnej średniej po
   ograniczeniu zakresu; nie podmieniać po cichu nieobsługiwanych przypadków.

   **Stan 2026-11-21:** wdrożono; commit `b20777a`. Dziewięć rodzin ciągłych
   korzysta z istniejących kwantyli bez zmiany Sample. Dokładne sumy dyadyczne
   obejmują floor, osiągalny zakres RNG, błąd siatki, interpolacji i konwersji.
   Limit 131072 obejmuje także próby konstruktora. Nierozstrzygnięta dokładność
   jest błędem. Testy wszystkich rodzin, dużych wartości i zachowania RNG,
   randomness/vet oraz trzy niezależne review przeszły; poprawiono dwa przypadki
   brzegowe (próby konstruktora i margines dla subnormalnych prawdopodobieństw).

4. **E6.2.4. Czysty kalkulator wydajności i wag** — przeliczyć przygotowane koszty
   CPU oraz łącza na wspólną jednostkę i znormalizować wagi do [0,1]. Testy
   obejmują wąskie gardła, 0ns CPU, jednakowe backendy i przypadki graniczne.
   Kalkulator nie zna silnika, UI ani aktualnego ruchu.

   **Stan 2026-11-21:** wdrożono; commit `5a19a58`. Czyste `capacity.Calculate`
   zwraca limity CPU/data/ACK, minimum i sprawdzoną wagę. Zachowuje kolejność,
   jawnie obsługuje zero i unbounded oraz odrzuca overflow/positive underflow,
   aby utrata precyzji nie wyłączała backendu wagą zero. Testy algorithms/vet
   i trzy review przeszły; doprecyzowano komentarz o zerowym koszcie CPU.

5. **E6.2.5. Backend i przygotowanie osi czasu** — podłączyć kalkulator do stanów
   scenariusza, przygotować wagi przed Start i stosować je przy zmianach zasobów
   lub składu. Dodać kontrakt `capacity`, walidację i ustrukturyzowane informacje
   o ignorowanych ręcznych wagach, wraz z minimalną zgodnością dekoderów
   frontendu/Results. CLI nie wymaga potwierdzenia; istniejące mapowania zostają.

   **Stan 2026-11-21:** wdrożono; commit `8a28a73`. Cała oś czasu ma przygotowane
   effectiveWeight i wyjaśnienia capacity, z cache podsumowań. Deklaracje manual
   zachowano oddzielnie. Warnings API/CLI obejmują jawne wagi we wszystkich stanach;
   Compiled.Normalized/Warnings oraz widoki i metadata są odłączonymi kopiami.
   Atomowe zmiany nie przenoszą mapowań ani nie zmieniają RNG. Planned preview
   korzysta z dopasowanego wyniku backendu, bez wzoru JS. Do E6.2.6 wspólny Apply
   blokuje konfliktujące deklaracje. Go/vet, 802 testy frontendu, tsc/lint/build,
   test przeglądarkowy i trzy zintegrowane review przeszły; drobne P5 poprawiono.

6. **E6.2.6. Ostrzeżenie i potwierdzenie w UI** — na podstawie jawnych deklaracji
   pokazać ignorowane wagi i okno przed Apply. Potwierdzenie stosuje dokument,
   anulowanie zachowuje poprzedni JSON i szkic. Obsłużyć natywny JSON i wspólną
   ścieżkę Compile and apply; brak ręcznych wag nie wywołuje okna. Możliwość
   zastosowania konfliktującego dokumentu w UI wystawić dopiero razem z tym oknem.

   **Stan 2026-11-21:** wdrożono; commit `a50702d`. Wspólny Apply oczekuje
   na decyzję przed zmianą JSON/source/preview; brak jawnych wag pomija okno.
   Lista obejmuje każdy stan i zero, z metadanymi backendu i fallbackiem z raw.
   Cancel/Escape/backdrop/abort/unmount zachowują dane i rozstrzygają oczekiwanie;
   fullscreen oddaje fokus oknu. 808 testów, tsc/lint/build, trzy review oraz
   przeglądarkowe potwierdzenie/anulowanie/brak domyślnego promptu przeszły.

7. **E6.2.7. Składnia `capacity` w języku** — dodać wybór polityki, kompilację,
   lokalną walidację i diagnostykę. Compile and apply korzysta z gotowego
   potwierdzenia z E6.2.6; jawna 0 też jest ignorowaną deklaracją, a domyślna 1
   po normalizacji nie jest traktowana jako wpisana przez autora.

   **Stan 2026-11-21:** wdrożono; commit `afa714f`. `weights capacity` kompiluje
   istniejący JSON, zachowuje deklaracje w bulk i `at`, używa wspólnego promptu.
   Dodano diagnostykę, referencję i testy zgodności. 811 testów, tsc/lint/build
   i trzy review przeszły. Przeglądarka potwierdziła F7, przejęcie fokusu,
   Escape bez utraty source/fullscreen oraz Apply bez uruchamiania symulacji.

8. **E6.2.8. Wyjaśnienie wyniku, dokumentacja i scenariusze** — pokazać dane
   użyte przez kalkulator i wyliczone wagi w podglądzie oraz wynikach. Dodać
   przykłady CPU bottleneck, ograniczenia łącza, zmiany zasobów i ignorowanych
   wag; sprawdzić pliki, bibliotekę, eksport i pełny przebieg w UI.

   **Stan 2026-11-21:** wdrożono; commit `bea1feb`. Wspólny panel capacity
   w planned/live/Results pokazuje limity, MSS/ACK oraz średnie z metodą i błędem.
   Wagi są czytelnie formatowane wyłącznie w UI; JSON/XLSX zachowują wartości.
   Trzy presety 180 s z kanonicznymi .lb/JSON obejmują CPU, asymetrię data/ACK
   i sampled CPU z dodaniem backendu, zmianą CPU oraz drain. W pełnym przebiegu
   CPU wolny backend miał 96,3% wykorzystania, szybki czterordzeniowy 38,1%.
   Zakończenie na horyzoncie pozostawiło cztery wolne transfery nieukończone;
   to oczekiwane ograniczenie CPU, nie błąd silnika. Krótkie testy TCP każdego
   przykładu kończą transfery i sprawdzają przypisania. Pełne Go/vet, 820 testów
   frontendu, TypeScript/lint/standardowy produkcyjny build i trzy review przeszły.
   Przeglądarka potwierdziła presety, slider 120 s, live oraz zapis i inspekcję
   Results po poprawnym krótkim runie. P5 długiej asercji rozbito i sprawdzono.
   Blok E6.1.3–E6.2.8 zakończony w 12 osobnych commitach, bez pushowania.

Każdy podetap obejmuje właściwe dla niego testy poprawności i przechodzi cały
ustalony flow review → poprawki → code quality → poprawki → final review
→ końcowe sprawdzenia → commit. Nie czekamy z commitami do końca bloku.
Zmiany publicznego kontraktu i minimalna zgodność jego odbiorców trafiają do
tego samego commita; późniejsze etapy rozwijają prezentację i przykłady.

Każdy algorytm ma osobny commit. W tym samym commicie otrzymuje konfigurację
JSON/DSL, walidację, testy, dokumentację i scenariusz w bibliotece. Nie odkładamy
tej integracji do E6.13. Source i Flow Hashing mają osobne commity, mimo że
historycznie należą do wspólnego zakresu 30. Warianty haszowania określają klucz,
stabilność wyboru i fallback. Algorytmy obciążeniowe korzystają z mapowań znanych
LB, bez podglądania wewnętrznych połączeń TCP backendu.
Dokumentacja każdego algorytmu ma osobną podstronę z przykładem w sekcji
**Load balancing algorithms** (`/docs/language/algorithms`), obok **Topology and
capacity**. Opis wag `manual`/`capacity` pozostaje przy zasobach backendów;
strony algorytmów odsyłają do niego zamiast powielać konfigurację wag.
Opis jest krótki i intuicyjny. Przykład dokumentacyjny pokazuje nieruchomą
topologię w stylu Planned topology oraz tabelę kierunkowych bajtów payloadu
i ruchu z nagłówkami, ze wskazaniem czasu pomiaru i przyczyny podziału.
Wartości potwierdza rzeczywisty przebieg symulatora; źródła i wyniki pozostają
w `visualizer/docs/examples/algorithms`, bez dodawania ich do Scenario library.
Nie zastępuje to niezależnego presetu funkcjonalnego wymaganego dla nowego algorytmu E6.

**Drugi przykład dokumentacyjny — 2026-11-22:** WRR, WLC, SED i NQ mają sekcję
`capacity-example`: 64 klientów oraz pięć backendów z 1/2/3/4/6 rdzeniami i kosztem
100 µs/pakiet. `weights capacity` wylicza wagi bez deklaracji ręcznych; karty
zachowują pochodzenie default 1 → waga efektywna. Łącza są szybsze niż nominalny
limit CPU. Tabela zasobów i wag uzupełnia statyczną topologię i kierunkowy ruch.
Natywne przebiegi dwukrotnie na algorytm potwierdziły 64 udane transfery i rozkład
4/8/12/16/24. To wspólny wynik tego stabilnego obciążenia, nie dowód identycznej
kolejności wyboru. Osobne źródła i wyniki w `docs/examples/algorithms/capacity`
pozostają poza Scenario library. Algorytmy ignorujące dodatnie proporcje wag
zachowują pojedynczy przykład. 916 testów, TS/lint/build, widok desktop/mobile
i trzy review przeszły. Zmiana nie zastępuje pełnego zakresu porównań E6.13.

Każdy etap przechodzi ustalony flow review i sprawdzeń, a następnie jest commitowany.
Istniejące połączenia zachowują
przypisanie mimo zmiany algorytmu, wagi lub dostępności kandydata; retransmisja
SYN nie wybiera backendu ponownie. Szczegóły poszczególnych algorytmów: sekcja 1.9.

**Polityki wag — uzgodnienie 2026-11-20:**

- Globalny wybór `fixed.weights.policy: manual|capacity` dotyczy wag bazowych.
  Domyślna polityka to `manual`; DSL to `weights manual` albo `weights capacity`.
  Polityka pozostaje stała w runie, a `weight` backendu można zmieniać w stanach.
  JSON i DSL mają tę samą semantykę; specyfikacja wzoru: `docs/capacity-weights.md`.
- `manual`: waga backendu jest opcjonalna, brak oznacza 1. Jawna wartość musi
  należeć do [0,1]; 0 wyklucza nowe przydziały, zachowując istniejące mapowania.
  Wagi są względnymi współczynnikami i nie muszą sumować się do 1.
- `capacity`: wszystkie ręcznie zadeklarowane wagi backendów są ignorowane,
  również jawne 0 i wagi w późniejszych stanach. Nie są fallbackiem ani mnożnikiem
  wyniku. Poprawność deklaracji nadal podlega walidacji; ostrzeżenie nie naprawia
  błędnej wartości. Drain i obserwowana dostępność pozostają osobnymi zasadami.
- Wzór daje szacowaną wydajność backendu w jednej jednostce, np. pakietach/s,
  ograniczoną przez CPU i istotne kierunki łączy; normalizacja względem największej
  wydajności daje wagę [0,1]. Przed implementacją ustalić referencyjny rozmiar
  pakietu, ruch powrotny, sposób wyznaczenia średniego kosztu z profilu CPU oraz
  przypadki zerowych i nieograniczonych zasobów. Skalarne 0ns CPU oznacza brak
  ograniczenia, nie zerową wydajność. Wzór nie zużywa strumieni RNG symulacji.
- Jawnie zdefiniować również wynik dla samych zerowych oszacowań i brakującego
  skończonego mianownika; nie dopuszczać dzielenia przez zero ani cichego powrotu
  do ignorowanych wag ręcznych. Rozkłady kosztu i parametrów łączy interpretować
  deterministycznie według udokumentowanych parametrów, bez losowania realizacji.
- Wyliczenia przygotować przed Start dla stanów całego scenariusza; gotowe wagi
  zastosować na początku oraz przy zadeklarowanych zmianach zasobów i składu
  backendów. Wartości są stałe między tymi zmianami. Polityka nie reaguje
  na bieżące kolejki, wykorzystanie CPU ani losowo zrealizowane ograniczenia.
  Takie reakcje należą do późniejszych polityk kontrolera E7.
- Dokumentacja języka i koncepcji wag musi wyraźnie pokazać: brak wagi daje 1
  w `manual`, `capacity` ignoruje ręczne wartości, dane wejściowe i wzór obliczeń,
  moment przeliczenia oraz przykład wag zadeklarowanych i zastosowanych.
  Wzór jest naszym uproszczeniem; IPVS przyjmuje gotowe wagi i sam nie realizuje
  tej polityki. Późniejszy zewnętrzny kontroler mógłby dostarczać mu wynik wzoru.
- Po `Compile and apply`, gdy poprawny dokument wybiera `capacity` i zawiera
  jawne ręczne wagi w dowolnym stanie, UI pokazuje okno potwierdzenia przed
  zastosowaniem dokumentu: „Capacity policy ignores the backend weights you
  entered and calculates weights from configured resources.” Lista wskazuje
  pomijane deklaracje. Akcje: „Apply capacity policy” oraz „Back to editing”.
  Rezygnacja zachowuje dotychczas zastosowany JSON; tekst źródła zostaje szkicem.
  Bez jawnych ręcznych wag nie pokazujemy tego okna. Domyślna 1 dopisana przez
  normalizację nie może być mylona z wartością świadomie wpisaną przez autora.
- Walidacja i komunikat o ignorowanych wagach mają spójną semantykę także dla
  natywnego JSON i CLI; backend nie wymaga interaktywnego potwierdzenia.
  Ostrzeżenie i okno są częścią E6.2, nie osobnym późniejszym etapem UI.

### Epic 7: control plane, automatyczne sterowanie, ataki i ochrona — wstępny plan 2026-11-19
**Stan realizacji — 2026-11-25 (opis obowiązujący):** E7.1–E7.10 są ukończone.
20 bloków E7 zapisano w osobnych commitach po implementacji, dokumentacji,
przeglądzie poprawności, przeglądzie jakości i końcowym review. Ostatni: `6aa1d62`.
E7.10 obejmuje 11 przypadków i 44 sekwencyjne uruchomienia: jeden wyłączony
z pomiarów warmup oraz trzy mierzone powtórzenia każdego przypadku. Wyniki
wirtualne były zgodne; raport, wejścia, środowisko i surowe wyniki znajdują się
w [examples/comparisons/e7-final](../examples/comparisons/e7-final/README.md).
Poniższy pierwotny opis zachowuje uzasadnienie i podział zakresu; aktualne nazwy
i semantykę ustala ten status.

- Sondy działają zawsze przez wspólną sieć i CPU; `health_checks` konfiguruje
  interwał, timeout oraz progi. Domyślnie: 2 s, 1 s, 3 porażki, 2 sukcesy.
- `base-weights manual|auto` / `fixed.baseWeights` ustala wagę bazową.
  Kontroler osobno wyznacza propozycję; zdrowie i drain ograniczają wagę zastosowaną.
- `control_plane` / `fixed.controlPlane` udostępnia `static`,
  `latency-threshold`, `load-threshold`, `latency-feedback`, `load-feedback`.
  Polityki latency używają sond, load — dostarczonych siecią raportów zasobów.
  Telemetria i decyzje są oddzielone od snapshotów UI; zmiany wag są lokalne w LB.
- Zwykłe publikacje zawierają podsumowanie. Końcowy wynik i inspektor udostępniają
  ograniczoną historię 256 zdarzeń z przyczynami, pomiarem i trzema wagami.
- `clients { mode syn-only }` tworzy źródła jednego SYN; nie kończą handshake
  i nie zwiększają liczników zwykłych transferów. `stop arrivals` zatrzymuje
  przyszłe narodziny. Tryb istniejącego źródła pozostaje zamrożony.
- `backend { protection { ... } }`: `rate-limit scope ip|global` z
  `packets-per-second` i `burst-packets`; oba zakresy mogą współistnieć,
  `off` wyłącza wybrany zakres. Limity dotyczą TCP przed CPU backendu.
- `handshake-limit N` wykorzystuje istniejący backlog: domyślnie 100,
  `0` oznacza brak limitu. Zmniejszenie limitu nie kasuje aktualnych handshake'ów.
- `syn-cookies off|on-overflow`: cookie bez rezerwacji backlogu, odtworzenie
  stanu po poprawnym ACK; zachowane SACK/ECN i zamykanie połączenia.
  To model uint64, nie format cookies Linuksa. Cookies nie chronią mapowań LB
  ani nie usuwają kosztu CPU i łączy. Domyślnie są wyłączone.
- RL, proces IPC i programowalne polityki użytkownika oraz adaptery innych LB
  pozostają Future. Nie należą do ukończonego tutaj zakresu E7.

Najważniejszy cel: wymienny control plane automatycznie dobierający wagi backendów
na podstawie obserwacji. Health checks dostarczają informacji, a scenariusze
przeciążenia i ataku pozwalają sprawdzić sterowanie oraz opcjonalną ochronę.

Control plane odpowiada na pytanie „jak zmienić podział przyszłego ruchu?”,
a scheduler balancera „gdzie skierować nowe połączenie przy obecnych wagach?”.
Są to osobne polityki: np. WLC może pracować ze stałymi wagami, kontrolerem
regułowym albo RL. Do sterowania wagami wybieramy scheduler, który je respektuje;
walidacja nie dopuszcza konfiguracji, w której wybrany algorytm ignoruje te zmiany.
W E7 proste polityki działają wewnątrz procesu z osobną odpowiedzialnością.
Dla RL planujemy osobny proces komunikujący się z symulatorem przez IPC.
Wspólny kontrakt dla różnych balancerów i adaptery pozostają w Future;
wydzielenie procesu RL nie wymaga wcześniejszej realizacji tych adapterów.

1. **Sieciowe health checks** — zastąpić bezpośredni odczyt dostępności probami
   przechodzącymi przez modelowane łącza, kolejki i CPU. Konfigurować interwał,
   timeout oraz progi uznania backendu za zdrowy lub niedostępny. Rozdzielić
   fizyczną awarię, administracyjne wyłączenie/drain i zdrowie obserwowane przez LB.
2. **Obserwacje i scoring** — określić dostępne metryki i okna ich agregacji.
   Liczniki są aktualizowane przy zdarzeniach; kontroler odczytuje ich różnice
   za wybrane okno, np. bajty, dropy i czas zajęcia CPU przez ostatnią sekundę.
   Odczyt nie wymaga budowania pełnego snapshotu topologii, JSON ani wysyłki do UI.
   Dostęp do CPU/kolejek backendu wymaga jawnie przesłanej telemetrii.
   Wymagane pomiary określa wybrana polityka; nie dodajemy osobnego wyboru
   profilu telemetrii. Przy samych probach kontroler korzysta z ich wyników
   i obserwacji ruchu LB.
   Kontroler widzi wyłącznie informacje uzyskane do bieżącego czasu wirtualnego;
   nie korzysta z przyszłych zdarzeń ani ukrytego stanu fizycznego backendu.
   Brak pomiaru jest osobnym stanem, nie zmierzonym zerem.
3. **Wymienne polityki wag i self-healing** — `static` zachowuje wagi bazowe
   dostarczone przez `manual` albo `capacity` z E6,
   `threshold` reaguje na przekroczenie progów i przywraca wagę po poprawie,
   `feedback` płynnie koryguje wagi z obserwacji, a `rl` korzysta z wyuczonej
   polityki. Najpierw implementujemy reguły jako punkt odniesienia dla RL.
   **Uzgodnienie 2026-11-20:** konfiguracja JSON/DSL pozwala jawnie wybrać
   jedną z kilku predefiniowanych polityk wag i ustawić jej parametry.
   Początkowy zestaw obejmuje `static`, `latency-threshold`, `latency-feedback`,
   `load-threshold` i `load-feedback`; `threshold` oraz `feedback` to rodziny
   współdzielące mechanizm reakcji. `rl` dochodzi wraz z integracją modelu.
   Wybór polityki jest oddzielny od algorytmu LB,
   np. WRR może pracować z progami albo feedbackiem. Parametry metryk,
   progów i wygładzania doprecyzujemy w E7; wspólny kontrakt polityki pozwala
   dodawać kolejne warianty. Każdy wariant dostaje opis, testy i scenariusz.
   **Dobór telemetrii przez politykę — 2026-11-24:** warianty `latency-*`
   korzystają z wyników sond, czasu odpowiedzi i wieku pomiaru. Warianty
   `load-*` wymagają dodatkowych raportów CPU, kolejek, ruchu i dropów backendu.
   `static` nie wymaga raportów zasobów; sondy dostępności działają zawsze.
   Częstotliwość raportowania pozostaje konfigurowalna. Backend wysyła wymagane
   raporty istniejącą siecią do LB, z kosztem zbierania, transmisji i przetwarzania;
   polityka otrzymuje dopiero dostarczone obserwacje, bez odczytu ukrytego stanu.
   Propozycje wag są stosowane lokalnie w LB, bez pakietu sterującego do backendu.
   Dokumentacja każdej polityki jawnie opisuje wymagane metryki, jednostki,
   częstotliwość, koszt i obsługę brakujących lub starych danych.
   Początkowo użytkownik wybiera gotowe polityki; własny kod kontrolera to Future.
   Porównanie z IPVS opisać precyzyjnie: IPVS udostępnia interfejs sterowania,
   a zewnętrzny program, np. Keepalived, dostarcza logikę kontroli i zmienia wagi.
   Nie przedstawiać IPVS jako wbudowanego programowalnego kontrolera.
   Wagi bazowe z osi czasu, propozycje kontrolera i efektywne wagi są oddzielne.
   **Uzgodnienie nazewnictwa i odpowiedzialności — 2026-11-24:** logika każdej
   polityki jest ukryta za wspólnym interfejsem, analogicznie do algorytmów LB.
   Interfejs otrzymuje obserwacje, wagi bazowe i parametry potrzebne do decyzji,
   a zwraca propozycję wag. Nie udostępnia polityce obiektów silnika, backendów
   ani kolejek. Sprawdzenie i zastosowanie propozycji należy do właściciela świata.
   Nazwy trzech wag w Go i ich krótkie komentarze mają jednoznacznie oznaczać:

   - `BaseWeight` — punkt wyjścia po zastosowaniu `manual` albo `capacity`;
     nie jest to zawsze surowa waga wpisana w konfiguracji backendu.
     Komentarz: `BaseWeight is the starting weight from manual settings or capacity calculation.`
   - `ProposedWeight` — propozycja kontrolera przed nałożeniem ograniczeń
     dostępności. Komentarz: `ProposedWeight is the weight requested by the controller before availability checks.`
   - `AppliedWeight` — waga używana przy wyborze nowych połączeń, po sprawdzeniu
     propozycji i uwzględnieniu zdrowia oraz drain.
     Komentarz: `AppliedWeight is the weight used by the LB after health and drain checks.`

   Dokumentacja podaje przykład `BaseWeight=1`, `ProposedWeight=0.4`,
   `AppliedWeight=0`, gdy backend jest w drain. Przed pierwszą decyzją używamy
   wagi bazowej z ograniczeniami dostępności; brak propozycji nie oznacza zera.
   **Nazwy wag bazowych — 2026-11-24:** docelowe deklaracje w języku to
   `base-weights manual` oraz `base-weights auto`, zamiast obecnego `weights`.
   Nazwa jest spójna z `BaseWeight`: wskazuje punkt wyjścia dla kontrolera,
   aktualizowany także na osi czasu, nie wyłącznie przy uruchomieniu.
   `manual` oraz obecne `capacity`
   określają źródło wag bazowych przy tworzeniu backendów oraz po zmianach
   konfiguracji na osi czasu. Nie blokują późniejszych korekt przez control plane.
   Zmienić nazwę `capacity` na `auto` spójnie w języku, JSON, walidacji,
   generatorze źródła, dokumentacji i bieżących przykładach. `auto` oznacza
   automatyczne wyznaczenie wag bazowych z nominalnych zasobów, nie feedback
   z bieżącej telemetrii. Do migracji parsera działająca składnia pozostaje
   `weights manual` / `weights capacity`; docelowe deklaracje `base-weights`
   są planem, nie już obsługiwaną składnią.
   Ustalić pierwszeństwo zmian scenariusza; kontroler respektuje administracyjne
   wyłączenie/drain i zaobserwowaną niedostępność. Ograniczyć skalę i częstotliwość
   korekt, dodać wygładzanie/histerezę, żeby badać i ograniczać oscylacje.
4. **Konfigurowalny harmonogram decyzji** — wybrać interwał wyliczania propozycji
   wag i jego zegar: domyślnie wirtualny, opcjonalnie rzeczywisty. Przykład:
   co 1 s wirtualną odczytać obserwację, wywołać politykę i zastosować decyzję.
   Pierwsza okresowa decyzja następuje po pierwszym interwale; wcześniej obowiązują
   wagi bazowe i ograniczenia dostępności. Okno obserwacji określamy osobno,
   np. decyzja co 1 s na podstawie ostatnich 5 s danych.
   Zdefiniować kolejność zmian konfiguracji, obserwacji i decyzji przy tym samym
   timestampie. Wagi stosuje właściciel silnika na granicy zdarzeń, atomowo
   względem wyboru backendu dla nowych połączeń.
   Zegar rzeczywisty jest trybem eksperymentalnym zależnym od tempa wykonania
   i sprzętu; samo ustawienie seeda nie gwarantuje wtedy powtarzalności decyzji.
   Szybki run może zakończyć się przed pierwszym okresem zegara rzeczywistego;
   nie traktujemy takiego przebiegu jako równoważnego harmonogramowi wirtualnemu.
   Timer tylko zgłasza krok, a właściciel silnika wykonuje go na bezpiecznej
   granicy, również przy braku ruchu w trybie odtwarzania. Ustalić obsługę
   opóźnionych zgłoszeń bez tworzenia nieograniczonej kolejki kroków.
   Zapisujemy faktyczny czas wirtualny odczytu i zastosowania decyzji.
   Ten harmonogram jest niezależny od snapshotów UI i zapisu Results/PostgreSQL.
5. **RL: trening i użycie modelu** — uczyć politykę zmiany wag na wielu
   scenariuszach/seedach: obserwacja → akcja → dalszy przebieg → nagroda.
   Przykładowy cel: skuteczny transfer z karą za opóźnienia, niepowodzenia
   i gwałtowne zmiany wag; dokładne miary, jednostki i wagi nagrody ustalić
   przed treningiem. Podsumowania runów nie zastępują interakcji z modelem;
   wykorzystanie logów wymaga zapisanych obserwacji, akcji i ich skutków.
   Rozdzielić wywołanie gotowej polityki, faktyczną zmianę wag oraz uczenie
   parametrów modelu. Decyzja co 1 s nie oznacza uczenia co 1 s ani obowiązku
   zmiany wagi przy każdym wywołaniu. Osobno konfigurować częstość uczenia,
   początkowo np. co N interakcji; wariant czasowy virtual/real dla opcjonalnego
   uczenia online doprecyzować oddzielnie od interwału decyzji.
   Pierwszy wariant: trening w osobnych przebiegach, potem ocena zamrożonej
   polityki, bez uczenia i eksploracji, na niewidzianych scenariuszach/seedach.
   Porównanie używa tych samych obserwacji i dozwolonych akcji co reguły.
   Trening działa bez frontendu, snapshotów UI i ograniczania tempa.
   Pierwszy wariant obsługuje jeden świat naraz; równoległe światy należą do
   [Future Work](#future-work-równoległość-i-komunikacja-między-procesami).

   **Próbkowanie i ocena efektów decyzji — doprecyzowanie 2026-11-24:**

   - Liczniki aktualizujemy przy zdarzeniach. Do RL wysyłamy małą obserwację
     z agregatami globalnymi i per backend, nie pełny stan ani każdy pakiet.
     Interwał decyzji jest konfigurowalny w czasie wirtualnym, np. 1 s;
     nie wynika z interwału snapshotów UI ani z szybkości obsługi IPC.
   - Na granicy `t` wysyłamy obserwację `s_t`. Model zwraca propozycję wag,
     silnik stosuje dopuszczalną akcję `a_t` i wykonuje kolejny okres symulacji.
     Na następnej granicy zbieramy skutki z przedziału po zastosowaniu akcji:
     `r_(t+1)` oraz `s_(t+1)`. Do treningu trafia kompletne przejście
     `(s_t, a_t, r_(t+1), s_(t+1))`, z faktycznym czasem trwania kroku.
     Nie oceniamy nowej decyzji na podstawie dropów sprzed jej zastosowania.
   - Miary okresu obejmują unikalne bajty payloadu dostarczone do odbiorcy,
     dropy z rozróżnieniem kolejek sieciowych i CPU, zakończenia/niepowodzenia
     połączeń oraz wykorzystanie zasobów. Bajty potwierdzone ACK u nadawcy
     są osobną miarą, opóźnioną przez powrót ACK; określić punkt pomiaru
     i dostępność każdej obserwacji. Retransmisje i duplikaty nie powiększają
     goodputu. Wypełnienie kolejek mierzyć także jako średnią ważoną czasem,
     maksimum i czas pełnej kolejki; sam stan na granicy kroku może ukryć burst.
     Dane backendu wymagają jawnego profilu telemetrii.
   - Powyższe miary służą do wyliczenia nagrody. Funkcja straty uczącej się
     sieci jest odrębna i zależy od algorytmu RL; liczba zgubionych pakietów
     może być składnikiem kary, nie jest automatycznie tą funkcją straty.
     Przed treningiem ustalić skalowanie, jednostki i wagi składników.
   - Oddzielnie konfigurować krok decyzji, okno obserwacji i częstość uczenia.
     Predykcja może odbywać się co krok, a aktualizacja parametrów dopiero
     po zebraniu porcji przejść. Nie wymagamy uczenia przed każdą predykcją;
     podczas oceny zamrożonego modelu uczenia nie wykonujemy w ogóle.
   - W pierwszym wariancie jeden świat ma najwyżej jedno oczekujące żądanie
     decyzji. Krótszy krok oznacza więcej predykcji i komunikacji na sekundę
     wirtualną, więc może znacznie spowolnić wykonanie eksperymentu. Mierzyć
     osobno koszt agregacji/serializacji, IPC, oczekiwania, predykcji i uczenia.
     Dobór interwału oprzeć na pomiarach bez nieograniczonego kolejkowania
     obserwacji. Grupowanie predykcji wielu światów pozostaje w Future Work.
   - Skutki mogą wykraczać poza jeden krok: nowe wagi dotyczą nowych mapowań,
     a już przypisane połączenia i TCP nadal oddziałują na kolejki. Nagroda
     opisuje wynik okresu; nie dowodzi, że wszystkie jego dropy spowodowała
     ostatnia decyzja. Uwzględnić to w horyzoncie oceny i interpretacji wyników.

   **Kierunek architektury — 2026-11-24: RL poza procesem symulacji.**

   - Symulator udostępnia obserwacje i przyjmuje decyzje przez IPC. Proces RL
     można napisać np. w Rust; wybór języka i biblioteki zostaje na później.
     Najpierw zwykłe komunikaty IPC, np. lokalny socket albo named pipe.
     Shared memory oraz jednoczesna obsługa wielu symulacji są w Future Work.
     Obecny interaktywny backend nadal ma jedną globalną symulację.
   - Parametry modelu RL są odrębnym stanem od wag backendów. Jeden właściciel
     modelu/optimizera porządkuje aktualizacje z kompletnych przejść.
     Inference korzysta z oznaczonej wersji modelu. Równoległe zbieranie
     doświadczeń i trening rozproszony nie należą do bieżącego zakresu.
   - Komunikaty identyfikują run, epizod, krok, czas decyzji oraz wersję modelu
     i konfiguracji. Odpowiedź dotyczy konkretnej obserwacji; odrzucamy decyzję
     dla starego kroku, zakończonego runu albo nieaktualnego zestawu backendów.
     Odbiornik IPC przekazuje wiadomość właścicielowi silnika. Tylko on stosuje
     akcję na granicy zdarzeń; gorutyna komunikacji nie zmienia stanu świata.
   - Pierwszy wariant używa synchronicznego `reset`/`step`: świat czeka
     na akcję na granicy decyzji.
     Czas oczekiwania na IPC wydłuża wykonanie eksperymentu, nie czas wirtualny
     ani modelowany RTT. Timeout IPC jest błędem lub jawnym fallbackiem,
     a nie automatycznie stratą pakietu w symulowanej sieci.
   - Asynchroniczny trening i porządkowanie doświadczeń z wielu procesów
     są odłożone do Future Work. Ocenę porównawczą wykonywać z zamrożonym
     modelem, ustalonymi krokami i zapisanymi akcjami; samo IPC nie daje
     powtarzalności.
   - Kolejki komunikatów mają limit. Ustalić backpressure, obsługę spóźnionych
     i powtórzonych odpowiedzi, timeoutów, utraty procesu RL oraz Stop/reset.
     Brak odpowiedzi nie może powodować nieograniczonego wzrostu pamięci;
     anulowanie oczekującego kroku musi pozostawać możliwe.

   **Propozycja kolejności, do potwierdzenia przy podziale E7 na commity:**
   teraz dopracować granice obserwacji/akcji przy `static`, `threshold`
   i `feedback`. Pełny proces RL, protokół IPC i trening pojedynczymi przebiegami
   i ewaluację wyuczonego modelu wydzielić do późniejszego etapu, po stabilizacji
   tych pomiarów i polityk. Nie blokują health checków, ataków ani ochrony E7.
   Nie ustalamy jeszcze miejsca względem E8/E9 ani terminu realizacji.

   **Konkretny interfejs środowiska RL:**

   - `reset(scenariusz, seed)` tworzy świeży świat i doprowadza go do pierwszej
     granicy decyzji z pkt 4, używając wcześniej wag bazowych. Zwraca początkową
     obserwację do działania albo informację, że epizod skończył się wcześniej.
     Reset obejmuje stan endpointów, mapowań, timerów, pomiarów i RNG.
   - `step(akcja)` sprawdza proponowane wagi backendów, stosuje je przez
     właściciela silnika i wykonuje model do następnej granicy decyzji albo
     końca epizodu. Zwraca obserwację, nagrodę, faktyczny upływ czasu wirtualnego
     i stan zakończenia. Korzysta z harmonogramu E7, bez drugiego zegara kroków.
   - Niepoprawna akcja daje jawny błąd bez zmiany świata i przesunięcia czasu;
     ograniczenie poprawnej propozycji przez drain/zdrowie jest raportowane
     jako różnica między żądanymi a zastosowanymi wagami.
   - Ustalić pierwszą granicę kroku i kolejność zdarzeń, konfiguracji oraz akcji
     przy tym samym timestampie. Początkowy trening używa czasu wirtualnego;
     tryb rzeczywisty pozostaje oddzielnym eksperymentem.
   - Rozróżnić zakończenie epizodu, przerwanie/limit i błąd silnika wraz
     z przyczyną. Błąd programu nie staje się automatycznie nagrodą za zachowanie
     modelowanego systemu. Ostatni krok może być krótszy; nagroda i dyskontowanie
     mają jawną podstawę czasową, aby interwał decyzji nie zmieniał po cichu celu.
   - Opcjonalny, wersjonowany zapis przejścia zawiera identyfikator epizodu/runu
     i kroku, wirtualny czas początku/końca oraz faktyczny upływ czasu kroku,
     obserwację, akcję żądaną i zastosowaną, nagrodę, następną obserwację,
     przyczynę końca i wersję polityki/modelu. Umożliwia
     analizę i odtwarzanie decyzji niezależnie od snapshotów UI.

   Jest to wewnętrzny kontrakt treningu i ewaluacji naszego symulatora;
   nie wymaga teraz wspólnego adaptera dla innych load balancerów ani wyboru
   konkretnego frameworka uczenia. Zapis przejść przygotować przy integracji RL;
   przechowywanie i przeglądanie zbiorów może korzystać z mechanizmów E8.

6. **Zastosowanie i ślad decyzji** — nowe wagi dotyczą nowych mapowań;
   istniejące TCP i retransmisje SYN zachowują backend. Długie połączenia
   opóźniają skutki zmiany wag; korekta nie zwiększa CPU ani pasma wspólnego LB.
   Zapisywać wejścia/okno, identyfikator i wersję polityki/modelu, propozycję,
   efektywne wagi i powód ograniczenia lub pominięcia decyzji.
7. **SYN flood — generator ruchu, zakres E7.8** — grupa klientów emituje
   odrębne próby SYN i nie kończy handshake po otrzymaniu SYN-ACK. Burst lub
   dłuższy napływ definiujemy istniejącym mechanizmem workloadu i osi czasu;
   legalny ruch działa niezależnie. SYN-y przechodzą zwykłą drogę przez łącza,
   kolejki i CPU LB oraz backendów, korzystając z istniejącego modelu TCP.
   **Zawężenie 2026-11-24:** w tym kroku dodajemy wyłącznie możliwość zadania
   takiego ruchu, konfigurację, testy i przykład. Nie dodajemy nowych limitów
   zasobów, timeoutów, rate limitingu ani SYN cookies. Rozbudowa skończonych
   zasobów z zakresu 38 pozostaje odrębną pracą, poza generatorem E7.8;
   pojemności zasobów nadal odróżniamy od opcjonalnych mechanizmów ochrony.
8. **Opcjonalna ochrona** — reguły dopuszczania/ograniczania handshake,
   rate limiting oraz SYN cookies backendu. Porównywać ochronę off/on przy tych
   samych limitach zasobów. Cookies nie usuwają kosztu mapowań LB; balancer
   pozostaje forwarderem L4, bez SYN proxy i kończenia TCP za backend.
9. **Scenariusze porównawcze** — zdrowy klaster, degradacja/awaria i powrót,
   burst oraz atak. Porównać polityki wag, długości okna i interwały decyzji
   przy tym samym workloadzie i dostępności telemetrii, a także ochronę
   off/on: powodzenie i czas handshake, goodput, zasoby, przyczyny dropów,
   czas powrotu i stabilność wag. Koszt wykonania symulatora mierzy E9.
   Uwzględnić długie połączenia,
   brak/stare obserwacje i powtarzalność trybu wirtualnego. Tryb rzeczywisty
   raportować osobno. Testy, dokumentacja i presety powstają przy poszczególnych
   funkcjach; ten punkt zbiera wspólne eksperymenty.

Scenariusze korzystają z istniejącej osi czasu do zadawania burstów i awarii;
nowy generator losowych awarii nie jest wymagany. Sieć i TCP zawsze działają
w czasie wirtualnym; opcja real dotyczy wyłącznie harmonogramu kontrolera.
Zachowujemy zakres TCP/L4, bez modelu aplikacji i przenoszenia aktywnego
połączenia na inny backend. Opisy ataku i ochrony z zakresów 37–41 oraz sekcji
1.13 pozostają podstawą szczegółowego podziału E7.

#### Podział polityk i ochrony na commity — uzgodnienie 2026-11-24

Poniższe identyfikatory odpowiadają zaakceptowanej liście E7.1–E7.10 z rozmowy:
E7.4 to `static`, E7.5 to threshold, E7.6 to feedback, E7.9 to ochrona backendów.
Ten podział ma pierwszeństwo przed wcześniejszą numeracją opisowych punktów E7.
Transport rozszerzonej telemetrii przygotowuje E7.2; polityki używają wspólnego
interfejsu i danych dostarczonych do LB. Nie dodajemy osobnego wyboru profilu.

- [x] **E7.4.1 — `static`.** Korzystać z wag bazowych `manual` albo `auto`
  (obecne `capacity`) z ograniczeniami zdrowia i drain, bez raportów zasobów.
  Nie tworzyć wariantu extended; sondy dostępności pozostają zawsze aktywne.
- [x] **E7.5.1 — `latency-threshold`.** Zmniejszać i przywracać proponowaną wagę
  według progów czasu odpowiedzi sond, z histerezą i obsługą wieku pomiarów.
- [x] **E7.5.2 — `load-threshold`.** Stosować reguły progowe do dostarczonych
  raportów CPU, kolejek, ruchu i dropów, bez odczytu ukrytego stanu backendu.
- [x] **E7.6.1 — `latency-feedback`.** Płynnie korygować proponowaną wagę na
  podstawie sond, z ograniczeniem skali zmian oraz obsługą brakujących pomiarów.
- [x] **E7.6.2 — `load-feedback`.** Wyznaczać cel i stopniowo korygować wagę
  z rozszerzonej telemetrii, współdzieląc mechanizm feedback z wariantem latency.

E7.9 ma jeden commit na mechanizm ochrony, deklarowany w bloku `protection`
wewnątrz `backend` albo `backends`:

- [x] **E7.9.1 — Rate limiting.** Token bucket w czasie wirtualnym; deklaracje
  `rate-limit scope ip { ... }` i `rate-limit scope global { ... }` przyjmują
  `packets-per-second` oraz `burst-packets`. `ip` oznacza źródłowe IP, a `global`
  cały dany backend. Oba zakresy mogą współistnieć; każdy najwyżej raz.
  Pakiet musi przejść oba limity. Określić rozliczanie odrzucenia i sprzątanie
  nieaktywnych wpisów per IP, bez nieograniczonego wzrostu pamięci.
- [x] **E7.9.2 — Limit niedokończonych handshake.** Udostępnić
  `handshake-limit N`, wykorzystując istniejące `HalfOpenConnections`
  i `MaxHalfOpen`. Duplikat SYN nie rezerwuje kolejnego miejsca; ustanowienie
  lub wygaśnięcie zwalnia rezerwację zgodnie z obecnym modelem TCP.
- [x] **E7.9.3 — SYN cookies backendu.** Dodać `syn-cookies off` oraz
  `syn-cookies on-overflow`. Po osiągnięciu limitu półotwartych połączeń
  odpowiadać bez nowej rezerwacji i tworzyć stan dopiero po poprawnym ACK.
  Ścieżka cookies obsługuje przepełnienie przed zwykłym odrzuceniem za pełny backlog.
  Cookies nie omijają rate limitingu, nie usuwają kosztu CPU/łączy i nie
  chronią automatycznie tablicy mapowań LB. Pozostajemy bez SYN proxy w LB.

- [x] **E7.10 — Porównania sterowania i ochrony.** Pięć polityk przy
  przeciążeniu CPU, osobna awaria i powrót backendu, cztery warianty ochrony
  przed SYN flood oraz stały scenariusz wydajności. Oddzielne miary goodputu
  w czasie wirtualnym, tempa wykonania i klas odrzuceń; wejścia i hashe
  umożliwiają odtworzenie pomiaru. Dokumentacja i końcowe review ukończone.

Każdy commit obejmuje własną integrację, konfigurację JSON/DSL, walidację,
dokumentację, testy i celowany przykład. Nie odkładać sprawdzania pojedynczych
mechanizmów do E7.10; E7.10 porównuje ich współdziałanie. Formuły i parametry
poszczególnych polityk doprecyzować przed ich implementacją.

### Epic 8: wyniki, diagnostyka, porównania i PostgreSQL — plan uzgodniony 2026-11-25
**Doprecyzowanie metryk po E7 — 2026-11-25:** kontrakt E8 ma jawnie
rozdzielić odrzucenia pakietów od odrzuceń zadań CPU. Kolejka CPU obsługuje też
zbieranie raportów i decyzje kontrolera; nie każde odrzucone zadanie oznacza
utracony pakiet. Mianownik procentu strat musi obejmować zdefiniowane emisje,
również lokalne pakiety kontrolne LB, a nie tylko emisje klientów/backendów.
Porównania E7 podają te klasy osobno i nie wywodzą uniwersalnej straty TCP
z sumy zadań CPU. Historycznych pomiarów nie przepisywać do nowej semantyki.
SYN-only źródła pozostają poza miarami powodzenia zwykłych transferów.
Dla percentyli zapisywać pokrycie i liczbę próbek: bezstanowy cookie nie daje
backendowi dokładnego czasu oryginalnego SYN, więc jego stary pomiar SYN–FIN
pomija takie połączenie; czasy mierzone przez klienta pozostają dostępne.

Cel: domknąć pomiar p95/p99, wykresy, diagnostykę ograniczeń oraz porównywanie
eksperymentów wraz z przeniesieniem rezultatów poza localStorage.
Zapis do PostgreSQL wykonuje osobny worker, bez operacji SQL w gorutynie silnika.

**Nowe percentyle tylko w końcowych Results — uzgodnienie 2026-11-26:** pierwsza
wersja p95/p99 faz transferu jest dostępna po zakończeniu symulacji, Stop
and save lub kontrolowanym błędzie silnika oraz finalizacji zapisu.
Nie wyliczamy ani nie publikujemy tych nowych
percentyli w live UI. Czasy zakończonych faz zachowujemy w modelu, a pojedynczy
rekord transferu przekazujemy do zapisu przy zakończeniu klienta lub końcu runu.
Późniejszy FIN/TIME_WAIT nie wydłuża wcześniej zakończonego pomiaru payloadu.
Nie potrzebujemy wcześniejszego zapisu faz ani dodatkowego agregatora live.
Dotychczasowy p95 życia połączeń jest osobną metryką i zachowuje swoją semantykę.

**Oddzielenie próbkowania od modelu — uzgodnienie 2026-11-26:** harmonogram
historii należy do warstwy obserwacji. Zdarzenia pomiarowe nie trafiają do
kolejki zdarzeń modelu i nie zużywają `MaxEvents` ani identyfikatorów jego
zdarzeń. Liczbę prób pomiaru i pominięć liczyć oddzielnie od `EventsExecuted`.
Pomiary nie należą też do `Pending` ani `NextEventTime` modelu.
Runner uzgadnia moment odczytu z czasem wirtualnym; stan odczytuje wyłącznie
właściciel świata, a worker bazy otrzymuje gotowe, odłączone dane. Oddzielna
gorutyna nie odczytuje ani nie modyfikuje żywych klientów, backendów lub kolejek.
Pomiary okresowe odczytują stan po zakończeniu wszystkich zdarzeń modelu
danego timestampu, włącznie ze zmianą konfiguracji. Próbki początku/końca
klienta powstają przy jego zdarzeniu lifecycle, bez dodatkowego zdarzenia modelu.
Dla sterowania w czasie wirtualnym i tych samych wejść sterujących zmiana
interwału, włączenie historii, pełny bufor lub awaria bazy nie zmieniają wyniku,
kolejności zdarzeń, RNG modelu ani przyczyny zakończenia symulacji.
Sam harmonogram historii nie przedłuża działania zakończonego modelu.
Koszt zbierania i zapisu może zwiększyć rzeczywisty czas wykonania, ale nie
obciąża symulowanych łączy/CPU. Sondy zdrowia i telemetria control plane
pozostają zdarzeniami modelowanej sieci i nadal zużywają jej zasoby oraz limit
zdarzeń; nie są historią zapisywaną do Results.
Sterowanie według zegara rzeczywistego i ręczne komendy mogą zależeć od tempa
wykonania; pełna zgodność wyników wymaga tych samych wejść w czasie wirtualnym.

**Historia wykresów — uzgodnienie 2026-11-25:** próbki stanu endpointów są
zbierane co konfigurowalny okres czasu wirtualnego. Zapis do bazy jest
asynchroniczny. Silnik nie czeka na kolejkę, SQL ani zwolnienie bufora;
wycofujemy propozycję spowalniania symulacji przy przeciążeniu zapisu.

- Historia wykresu dopuszcza brakujące próbki. Przekazanie ma być nieblokujące;
  pełny bufor oznacza natychmiastowe odrzucenie nowej próbki, bez czekania,
  ponawiania lub podmieniania już przyjętych danych. Zwiększyć licznik pominięć
  i zachować oznaczenie pokrycia. Worker dostaje odłączone, ograniczone partie.
  Przeciążenie ograniczać już przed odczytem wszystkich endpointów, alokacją
  i serializacją. Budżet tworzenia próbek w czasie rzeczywistym oraz ograniczona
  liczba kandydatów na turę zapobiegają obciążeniu silnika samym generowaniem
  historii. Próbki zachowują znaczniki czasu wirtualnego. Gdy zapis dotyczy
  części endpointów, zapewnić jawny, równomierny wybór zamiast zawsze pierwszych ID.
- Dla wybranych klientów dodatkowo wyzwalać próbkę przy utworzeniu i przy
  zakończeniu ich działania, niezależnie od okresowego interwału. Klient żyjący
  od 0 do 10 ms przy interwale 50 ms ma, przy dostępnym budżecie, próbki
  brzegowe w 0 i 10 ms.
  Końcowe wartości przechwycić przed sprzątnięciem stanu. Przechowywać rodzaj
  próbki, rzeczywisty czas wirtualny, stabilne ID i kolejność, również gdy
  próbki brzegowa i okresowa mają ten sam timestamp. Zapobiec wielokrotnej
  emisji tej samej próbki zakończenia przez powtórne callbacki i anulować
  przyszłe okresowe pomiary zakończonego klienta. Nie nadawać nieudanym lub
  anulowanym transferom czasu ukończenia sukcesem; zapisać ich właściwy wynik.
  Próbki brzegowe stosują wybór metryk i wspólny limit bufora; pełny bufor nadal je
  odrzuca bez retry, z jawnym oznaczeniem braków. Bezwarunkowego zachowania
  każdego początku/końca nie obiecujemy przy ograniczonej pamięci i przeciążeniu.
  Zakończenie transferu danych i zakończenie klienta/połączenia są odrębnymi
  zdarzeniami: czas do końcowego ACK danych nie obejmuje późniejszego FIN/TIME_WAIT.
  Koniec runu z aktywnym klientem oznacza obserwację częściową, a nie sukces
  lub awarię tego klienta.
- Sprzężenie zwrotne reguluje odstęp między pomiarami w czasie wirtualnym.
  Wysokie zapełnienie bufora podwaja aktualny interwał; po ustabilizowaniu
  obciążenia można stopniowo wracać do interwału użytkownika, z histerezą.
  Progi (np. 75%/25%) i okres oceny ustalić jako parametry. Oceniać najwyżej
  raz na okno czasu rzeczywistego, aby kolejne nieudane próby wirtualne nie
  powodowały natychmiastowej kaskady zmian. Przeplanować następny pomiar
  w harmonogramie obserwacji; nie zmieniać tempa ani zegara symulacji.
  Zapisywać faktyczne timestampy, zmiany interwału i przyczyny ograniczenia próbkowania.
- Bufor historii ma wewnętrzny limit w backendzie aplikacji, początkowo 16 MiB.
  Współdzielą go rekordy `metric_samples` i `transfer_measurements`, również
  przy wyłączonej historii wykresów. Oba rodzaje rekordów korzystają z tych
  samych limitów `maxHistorySamples` i `maxHistoryPayloadMiB`, rezerwacji oraz
  zasad odrzucania i retry. Jeden pomiar transferu zużywa jeden rekord budżetu
  i swój rozmiar `record_payload_bytes`. Brak miejsca oznacza pominięcie pomiaru
  z oznaczeniem pokrycia; p95/p99 dotyczą zapisanych pomiarów.
  Użytkownik nie konfiguruje rozmiaru bufora; pole `bufferMiB` usuwamy
  z proponowanego kontraktu konfiguracji metryk.
  Limit obejmuje częściowe partie, kolejkę i partie w locie/oczekujące na retry.
  Zapełnienie tego bufora steruje zwiększaniem wirtualnego interwału pomiarów;
  pełny bufor natychmiast odrzuca nową próbkę bez ponowienia.
  Osobno ograniczyć całkowity budżet historii runu: liczbę rekordów oraz rozmiar
  danych obejmujący wszystkie endpointy, zdarzenia i metadane.
  Każdy run ma liczniki `savedSamples` i `savedPayloadBytes`, aktualizowane
  dopiero po potwierdzonym COMMIT, oraz osobne rezerwacje próbek/bajtów
  przyjętych do bufora i zapisu. Bajty liczyć jako liczby całkowite; MiB są
  jednostką konfiguracji i prezentacji, a rozmiar payloadu ma jedną spójną definicję.
  Dopuszczenie atomowo sprawdza wolne miejsce w buforze oraz oba warunki
  `saved + reserved + incoming <= limit`. Przyjmować tylko pełne rekordy;
  odmowa z powodu pełnego bufora nie zużywa budżetu runu.
  Brak rezerwy na kolejną próbkę zamyka zbieranie i wymusza wysłanie przyjętej
  niepełnej partii. Nie czyścić jej przed zapisem: przy limicie 10 próbek
  i progu batcha 1000 wyrzuciłoby to całą historię przed pierwszym zapisem.
  Przy potwierdzonym zapisie przenosić rezerwację partii do liczników saved
  dokładnie raz. Retry zachowuje rezerwację i identyfikatory; potwierdzona
  powtórka z deduplikacją nie nalicza zapisanych rekordów dwukrotnie.
  Brak potwierdzenia COMMIT po wyczerpaniu prób oznacza zapis niepewny.
  Dla budżetu zakładać, że cała taka partia trafiła do bazy: zachować jej
  rezerwację liczby próbek i bajtów, ale nie zwiększać liczników potwierdzonego
  zapisu. Po zakończeniu lokalnej operacji zwolnić payload z RAM; wystarczy
  zachować małe metadane partii i jej niepewnego statusu. Zwolnienie RAM nie
  zwraca tej części budżetu historii. To proste zabezpieczenie bez dodatkowego
  mechanizmu odzyskiwania; ceną może być niewykorzystana część limitu.
  Gdy `savedSamples >= maxHistorySamples` LUB bajty osiągną
  `maxHistoryPayloadMiB`, od razu zamknąć dopływ i wyczyścić oczekujące dane
  tego runu w RAM. Dane już zapisane w bazie pozostają; nie jest to Stop and clear.
  Czyszczenie nie obejmuje innych runów i nie może zwolnić pamięci partii,
  której nadal używa operacja SQL w locie. Tę część rozliczyć po jej zakończeniu.
  Przy ścisłych rezerwacjach potwierdzone osiągnięcie limitu zwykle oznacza
  już brak odrębnych oczekujących danych; clear jest dodatkowym zabezpieczeniem.
  Opróżnianie RAM ani zakończenie retry nie wznawia historii zamkniętej przez
  budżet. Nie wyzwalać dalszych pomiarów okresowych ani brzegowych do tej historii
  i nie przyjmować nowych rekordów transferów po odcięciu wspólnego budżetu.
  Symulacja i końcowe agregaty nadal działają. Zachować początek historii,
  bez rozrzedzania istniejących danych lub usuwania najstarszych rekordów.
  Limit liczby próbek liczy łącznie rekordy endpointów i pomiarów transferów,
  a nie liczbę batchy lub tur pomiaru.
  W Results, API i eksporcie podać czas zatrzymania rejestracji, przyczynę
  (limit próbek lub bajtów), rzeczywisty zakres zapisanych danych i pokrycie.
  Wykres kończy się na ostatnich dostępnych punktach; nie interpolować odciętego
  ogona aż do końca runu. Retencję gotowych wyników ustalić osobno.
- Przed Start pokazać liczbę spodziewanych próbek i orientacyjny rozmiar danych
  dla zakresu endpointów, interwału i czasu symulacji. Oznaczać konfiguracje
  skrajnie kosztowne, np. 50 tys. stale aktywnych klientów przez dobę co 1 s.
  Ostrzeżenie uzupełnia budżet danych; samo nie zapewnia ograniczenia rozmiaru.
  W edytorze konfiguracji metryk stale pokazywać szacowaną liczbę bajtów
  na próbkę według wybranych pól, przeliczaną po zmianie poprawnej konfiguracji.
  Rozróżnić rozmiar próbki jednego endpointu (dla każdego typu) i całej partii
  zbieranej w danym momencie. Jawnie opisać przyjęty format, narzut i kompresję;
  podawać przybliżenie lub zakres, bez obietnicy dokładnego rozmiaru na dysku.
- Próbki zapisują rzeczywisty timestamp wirtualny i zakres pomiaru. UI może
  interpolować wartości liczbowe między dostępnymi punktami; przejścia stanów
  i zmiany konfiguracji pokazuje jako zdarzenia lub przebieg schodkowy.
  Liczniki pakietów, bajtów i dropów zapisywać narastająco. Tempo obliczać
  z różnicy dostępnych liczników i ich faktycznego odstępu czasu; pominięty punkt
  nie może powodować zgubienia przyrostu ani dzielenia przez nominalny interwał.
  Interpolacja służy prezentacji. Eksport zachowuje braki, znaczniki czasu i pokrycie,
  bez tworzenia fikcyjnych pomiarów w lukach ani ukrywania długich przerw.
- Końcowe liczniki i podsumowanie runu pochodzą z backendu, niezależnie
  od pominiętych próbek historii. Nowe percentyle końcowych Results korzystają
  z zapisanych rekordów transferów, z uwzględnieniem ich braków i pokrycia.
  Percentyli nie wyliczamy z interpolacji wykresu.
  Dokument końcowy ma własną ograniczoną pojemność i ochronę przed nadpisaniem
  przez próbki. Pełna kolejka wyników lub niedostępna baza daje jawny stan
  niezapisanego wyniku; nie zatrzymuje silnika i nie daje obietnicy bezwarunkowego
  odzyskania wszystkich rezultatów po awarii.

**Kolejność uzgodniona 2026-11-25:** najpierw przygotować PostgreSQL w Compose,
potem kontrakt metryk i schemat tabel. Następnie sampler z buforem, worker
batchowania oraz finalizacja i czyszczenie; te podstawy poprzedzają kwerendy
i Results. Poniższa lista 11 etapów jest wspólnym planem E8; największy etap
zapisu został rozdzielony według odpowiedzialności, bez zmiany zakresu.
Końcowy podział etapów na reviewable commity ustalimy osobno.

**Wybór metryk — uzgodnienie 2026-11-25:** użytkownik ma osobny edytor
konfiguracji rejestrowania wyników. Określa zakres endpointów/grup, wybrane
metryki, interwały czasu wirtualnego i budżety historii. Backend stosuje wybór
przed tworzeniem i kolejkowaniem próbek; samo filtrowanie odpowiedzi API nie
rozwiązuje kosztu zbierania, transmisji do bazy ani przechowywania.

- Konfiguracja rejestrowania jest zapisywana z runem i walidowana przed Start,
  na frontendzie i backendzie. Dotyczy zapisu/prezentacji; obliczenia niezbędne
  dla TCP i telemetria używana przez control plane zachowują swoje wymagania.
- W roboczym kontrakcie na górze są `limits.maxHistorySamples` i
  `limits.maxHistoryPayloadMiB`; dalej `metricsConfigVersion` i `history`.
  `history.loadBalancer`, `history.backends` i `history.clients` określają
  `everyVirtualSeconds` oraz `fields`; `select` wybiera wszystkie endpointy,
  wskazane ID lub grupy klientów. `bufferMiB` nie jest opcją użytkownika.
- Uzgodnione nazwy obejmują `txBytes`, `rxBytes`, `droppedPacketsCPU`,
  `droppedPacketsNetwork`, `offeredPacketsCPU`, `offeredPacketsNetwork`,
  `cpuUtilization`, `queuePackets`,
  `receivedDataPackets`, `dataACKPacketsSent`, `confirmedPayloadBytes`,
  `cwndBytes`, zgodnie z dostępnością dla danego rodzaju endpointu.
  `cpuUtilization` zapisujemy w całych procentach 0–100, po zaokrągleniu
  na potrzeby archiwum; nie zmienia to precyzji telemetrii używanej przez
  control plane. `droppedPacketsCPU` obejmuje tylko
  odrzucone zadania obsługi pakietów, a inne zadania CPU mają osobną semantykę.
  `offeredPacketsCPU` liczy wszystkie próby przekazania pakietu do tego samego
  zasobu CPU, również odrzucone, bez zadań raportowania lub obliczania wag.
  `offeredPacketsNetwork` liczy próby przyjęcia pakietu przez te same zasoby
  sieciowe, których odrzucenia obejmuje `droppedPacketsNetwork`. Uwzględniać
  SYN, FIN, RST, ACK, sondy, telemetrię i retransmisje; każdą próbę w danym
  zasobie liczyć raz. Nie dublować statystyk wspólnego dispatchera i jego łącza.
  Są to liczniki narastające. Procent odrzuceń danego zasobu to
  `100 * SUM(delta(dropped)) / SUM(delta(offered))` dla tego samego zakresu.
  Nie jest to odsetek unikalnych pakietów utraconych na całej trasie;
  nie sumować procentów CPU i sieci jako straty end-to-end.
  `receivedDataPackets` obejmuje retransmisje, `dataACKPacketsSent` liczy
  wysłane potwierdzenia danych; liczby tych zdarzeń nie muszą być równe.
  `uniquePayloadBytesReceived` nie należy do uzgodnionego katalogu.
- **Pola diagnostyczne samplera — uzgodnienie 2026-11-26:** dodać wybieralne
  liczniki poniżej. Wszystkie czasy są narastające i wyrażone w nanosekundach
  wirtualnych, z doliczeniem trwającego oczekiwania do chwili odczytu.
  Aktualizować je przy zmianach stanu modelu, bez dodatkowych zdarzeń silnika.
  Odczyt jest obserwacją i nie zmienia przebiegu symulacji.

  | Pole | Zakres | Znaczenie |
  | --- | --- | --- |
  | `cpuQueueWaitNanoseconds` | LB, backend | Suma czasu oczekiwania pakietów w FIFO CPU, bez czasu obróbki. |
  | `networkQueueWaitNanoseconds` | LB, backend, klient | Suma czasu oczekiwania pakietów w przypisanych zasobowi kolejkach sieciowych, bez transmisji i podróży. |
  | `egressBandwidthBlockedNanoseconds` | LB | Czas, gdy gotowe wyjście czeka na wspólny limit przepustowości LB; źródłem jest istniejący `Egress.BudgetWait`. |
  | `cwndBlockedNanoseconds` | klient | Czas, gdy nowe dane są gotowe do wysłania, lecz algorytm congestion control nie daje potrzebnego miejsca w locie. |
  | `rwndBlockedNanoseconds` | klient | Czas, gdy nowe dane są gotowe, lecz granica okna odbiorcy nie pozwala ich wysłać. |
  | `workloadGapWaitNanoseconds` | klient | Czas, gdy zostały nowe dane, ale trzeba czekać na ich termin wynikający z odstępu ruchu w scenariuszu. |
  | `dataACKPendingNanoseconds` | klient | Czas, gdy choć część wysłanego payloadu nie ma jeszcze kumulacyjnego ACK. |

  CPU i kolejki sieciowe sumują oczekiwanie po pakietach: dwa pakiety czekające
  po 3 ms dają 6 ms. Uwzględnić również oczekiwanie przerwane awarią/usunięciem,
  do chwili zakończenia życia zasobu. CPU liczy wyłącznie obsługę pakietów;
  obecne `Host.QueueWaitTotal` pomija niezakończone oczekiwania, a integratory
  kolejki obejmują też zadania raportowania/sterowania. Nie podłączać tych
  wartości bez rozdzielenia rodzajów pracy i poprawnego domknięcia pomiaru.
  Przypisanie kolejek sieciowych musi odpowiadać zakresowi liczników network
  danego endpointu; nie liczyć ponownie tej samej kolejki przez dispatcher i Link.
  Potrzebne liczniki oczekiwania kolejek sieciowych uzupełnić w modelu.

  Blokadę wspólnego egress i okresy nadawcy liczyć raz na dany zasób/klienta,
  niezależnie od liczby oczekujących pakietów. Są to inne miary niż suma
  oczekiwania po pakietach. `cwnd`/`rwnd` dotyczą aktywnego transferu po
  handshake, bez zamykania TCP, i stosują rzeczywiste warunki wysyłania nadawcy
  (dostępne miejsce okna, granica okna peer oraz reguły SACK), nie samo porównanie
  zapisanych wartości `cwndBytes` i `rwndBytes`. Przy równoczesnym ograniczeniu
  oba liczniki mogą rosnąć; raport nie sumuje ich jako rozłącznych przyczyn.
  `workloadGapWaitNanoseconds` nie obejmuje pacingu congestion control ani
  oczekiwania na końcowe ACK po wysłaniu całego payloadu.
  `dataACKPendingNanoseconds` obejmuje zwykłe RTT, także bez strat; nie dowodzi
  oczekiwania na retransmisję. Straty analizować razem z licznikami retransmisji
  i stanem RTO, bez wywodzenia przyczyny z samego czasu oczekiwania na ACK.
  Nowe liczniki nadawcy trzeba dodać; rozmiar okna nie zastępuje tych pomiarów.

  Do `history.backends.fields` dodać też `baseWeight`, `proposedWeight`
  i `appliedWeight`: odpowiednio wagę bazową, propozycję kontrolera i wagę
  faktycznie używaną przy wyborze nowych połączeń. Wartości odczytywać ze stanu
  LB przypisanego do backendu, nie z fizycznego serwera. Są to próbki wartości,
  nie liczniki narastające: nie wyliczać z nich SUM jak z przyrostów pakietów.
  Historia wag ma interwał wybrany dla backendów; może pominąć zmiany między
  próbkami. To próbkowana historia do oceny stabilności, nie pełny dziennik
  decyzji ani obietnica odtworzenia dokładnego czasu każdej zmiany.
  Nie zastępować jej obecnym logiem ostatnich 256 decyzji control plane.

  Wszystkie te pola podlegają wyborowi przed Start, wspólnemu buforowi,
  budżetom runu i regułom braków/`NO DATA`. Rozszerzyć katalog, estymator
  rozmiaru próbek, kontrakt, stały schemat i dokumentację przykładów.
- Schemat bazy jest stały. Wybór użytkownika nie tworzy nowych tabel lub kolumn.
  Dopuszczalne są brakujące wartości/niewystępujące rekordy wybranych miar,
  zgodnie z uzgodnionym modelem tabel; brak pomiaru nie oznacza wartości zero.
  Manifest odróżnia miarę niewybraną od wybranej historii z brakującymi próbkami.
- Brak dostępnych danych dla metryki pokazuje pusty wykres z napisem `NO DATA`
  i krótką przyczyną po angielsku. Dla niewybranej metryki:
  `Reason: This metric was not selected in the sampler configuration.`
  Dla miary pochodnej bez wymaganych pól podać brakujące nazwy, np.
  `Reason: Required fields were not selected: offeredPacketsNetwork.`
  Osobno rozróżnić endpoint niewybrany do rejestracji, brak zapisanych próbek
  w danym zakresie, zbyt mało próbek do wyliczenia przyrostu oraz brak prób
  przekazania pakietu do wybranego zasobu w tym przedziale.
  Nie przypisywać każdego pustego wykresu pominięciu pola w konfiguracji.
  API zwraca stabilny kod przyczyny i listę brakujących zależności, jeśli dotyczy;
  frontend wyświetla komunikat zgodny z konfiguracją i manifestem wyniku.
  Brak danych nie zastępuje wartości zerem ani linią na poziomie 0.
  Rzeczywiste 0 odrzuceń przy dodatnim mianowniku jest poprawnym wynikiem 0%.
  Przy częściowej historii zachować dostępne punkty i oznaczyć luki/pokrycie;
  `NO DATA` dotyczy metryki bez poprawnych wartości w wybranym zakresie.
  Pojedyncza próbka narastającego licznika nie wystarcza do wyliczenia przyrostu
  bez dostępnej wcześniejszej wartości; przyczyną jest wtedy zbyt mało próbek.
  Ładowanie nadal pokazuje skeleton, błąd zapytania ma osobny stan błędu.
- Dokumentacja zawiera kompletny wzorzec konfiguracji, minimalne przykłady,
  presety, katalog pól z jednostkami i dostępnością dla typów endpointów,
  semantykę pominięcia pól, interwałów i budżetów oraz błędy walidacji.
  UI pozwala wkleić konfigurację i wybrać/zmodyfikować przykład. Ostateczną
  składnię JSON i wartości domyślne uzgodnić przed implementacją.
- Estymacja danych obejmuje wybrane zakresy, metryki i interwały; tempo zapisu
  zależy od rzeczywistego czasu wykonania. Przyspieszony run może generować
  historię szybciej niż pozwala połączenie z bazą; kolejka pozostaje ograniczona,
  próbkowanie dopuszcza braki, a silnik nie czeka na dostępność sieci lub SQL.

**Agregacje kwerendami — uzgodnienie 2026-11-25:** przechowywać wybrane,
zwarte liczniki i pomiary źródłowe. Kwerendy mogą wyliczać przebieg throughputu,
drop rate oraz agregaty backendów/grup w uzgodnionych oknach czasu, bez zapisu
każdej pochodnej miary jako kolejnej serii. Liczniki narastające najpierw
przeliczać na przyrosty per endpoint z uwzględnieniem faktycznych odstępów.
Łączny drop rate oznacza sumę odrzuceń podzieloną przez sumę odpowiadających
im pakietów rozpatrzonych w tym samym zakresie i oknie; średnia procentów
endpointów ma inną semantykę. Nie mieszać etapów/kategorii odrzuceń ani zadań CPU
z pakietami. Zerowy lub nieznany mianownik oznacza brak wyniku.

**Uproszczenie agregacji — zaakceptowane 2026-11-25:** `AVG` oznacza zwykłą
średnią arytmetyczną ze wszystkich zapisanych, dostępnych próbek wybranej miary
w zakresie zapytania. Każda próbka ma tę samą wagę; nie ważymy czasem,
nie odtwarzamy stałej siatki i nie korygujemy średniej ze względu na adaptacyjny
interwał. UI i dokumentacja nazywają wynik „średnią z próbek”. To świadomie
przyjęte uproszczenie także przy brakujących obserwacjach.
Braki pokazujemy przez liczbę próbek, pominięć i zakres danych; kwerenda nie
odtwarza dokładnie czasu zdarzeń w lukach, a interpolacja pozostaje prezentacją.
Definicja miary pochodnej wskazuje wymagane liczniki. Przy ich niewybraniu
konfiguracja/UI pokazuje brak dostępności tej miary, bez zastępowania zerem.
Agregacja w SQL ogranicza odpowiedź do UI; mały transfer do bazy wymaga
selekcji pól, interwału i zakresu endpointów przed zapisem. Opcjonalny zapis
agregatów grupowych może dalej zmniejszać dane, z jawnym ograniczeniem
możliwości późniejszego odtworzenia historii pojedynczych endpointów.

**E8 ukończone 2026-11-26:** wszystkie etapy poniżej wdrożono w 12 commitach.
E8.10 podzielono na zapis macierzy CLI i cykl życia writerów (`01e3550`)
oraz API/UI porównań serii (`e93136e`). Każdy etap przeszedł niezależne
code review, poprawki, code-quality review i końcowe review; brak pozostałych P1–P3.
Końcowe sprawdzenie: `go test ./...` z prawdziwym PostgreSQL, `go vet ./...`,
1069 testów frontendu, lint i build obrazów. Sprawdzono HTTP/WebSocket/SQL
dla trzech workloadów, limit historii, kontrolowany błąd, Stop/save i Stop/clear.
Przeglądarka potwierdziła zapis, leniwe pobieranie wykresów/percentyli i porównanie
macierzy czterech uruchomień. Wyniki i polecenia: `docs/recording-verification.md`.
Pomiary bufora 16/32/64 MiB dla liczników, diagnostyki i transferów uzasadniają
pozostawienie domyślnych 16 MiB. Granica wewnętrzna: 128 000 000 bajtów.
Większy bufor wydłuża tolerowany burst startowy, nie rozwiązuje trwałego przeciążenia.
Results korzysta z PostgreSQL; eksport JSON/XLSX obejmuje jawnie wskazane,
ograniczone raporty. Próby z niepełną historią zachowują informację o brakach.
Automatyczne odtwarzanie starych wyników localStorage nie jest częścią E8.
Optymalizacje sekwencyjne i profilowanie pozostają w E9; równoległość jest w Future Work.

1. **PostgreSQL i uruchamianie aplikacji — E8.1 wdrożone, commit `6209aa7`** — dodać osobny serwis bazy w Compose,
   trwały wolumen, healthcheck i konfigurację połączenia backendu przez środowisko.
   Baza działa w swoim kontenerze; obrazy backendu i frontendu zachowują swoje role.
   Uzgodnić uruchamianie migracji i sprawdzić połączenie oraz zachowanie danych
   po odtworzeniu kontenera. Rozdzielić gotowość HTTP i dostępność zapisu do bazy:
   niedostępny PostgreSQL ma być widocznym stanem zapisu, bez SQL w silniku.
   Zaktualizować instrukcję lokalnego startu i konfiguracji połączenia.
   Wykonano 2026-11-26: PostgreSQL 18 w Compose z trwałym wolumenem,
   `LB_DATABASE_URL`, osobny `internal/storage` z ograniczoną pulą pgx,
   transakcyjne migracje z ledgerem/checksum oraz cache `GET /storage/status`.
   HTTP i symulacja działają przy niedostępnej bazie; CLI pozostaje bez SQL.
   E8.1 tworzy tylko metadane migracji, bez tabel wyników i samplera.
   Przeprowadzono code review → poprawki → code-quality review → uproszczenia
   → końcowy niezależny review bez dalszych P1–P3. Przechodzą `go test ./...`
   z realnym PostgreSQL, `go vet ./...`, build natywny i obraz backendu.
   Test Docker: storage 200 → 503 → 200, HTTP health 204 podczas awarii,
   symulacja zakończona podczas awarii oraz dane i jedna wersja migracji
   zachowane po odtworzeniu kontenera. Rozmiar bufora i zapis wyników należą
   do kolejnych etapów. Dodatkowe sześć propozycji z drugiego review planu
   odłożono decyzją użytkownika; nie rozszerzają aktualnego zakresu E8.

2. **Kontrakt wyniku i konfiguracja metryk — E8.2 wdrożone, commit `82377c9`** — identyfikacja przez `runId`, konfiguracja,
   seed, wynik zakończenia, podsumowanie i szeregi metryk z oznaczeniem czasu.
   Jawnie rozdzielić percentyle czasu handshake, transferu payloadu, całego
   transferu do końcowego ACK oraz życia połączenia; RTT pozostaje odrębną miarą.
   Ustalić zdarzenia początku/końca, zakres globalny i per backend, okno czasu
   wirtualnego, sposób przypisania pomiaru do okna oraz metodę liczenia percentyli.
   Każda wartość ma jednostkę, liczbę próbek i informację o podstawie agregacji.
   Wynik jest zachowywany w Results po poprawnym zakończeniu, Stop and save
   albo kontrolowanym błędzie silnika, z osobnym statusem wykonania i zapisu.
   Recorder historii działa w backendzie, niezależnie od UI i dostarczenia ramek
   WebSocket; serie są przerzedzalne, końcowe agregaty mają osobną semantykę.
   Pomiary źródłowe percentyli powstają w backendzie, niezależnie od historii wykresu.
   Nowe percentyle udostępniamy w końcowych Results po finalizacji zapisu;
   ich wyliczanie w live UI nie wchodzi w pierwszą wersję E8.
   Przed schematem tabel uzgodnić manifest wyniku, dokument podsumowania i format
   partii historii, razem z budżetem danych, zakresami i polityką pomijania próbek.
   Uzgodnić reprezentację liczników i czasów bez utraty precyzji oraz znaczenie
   brakujących danych. Źródło i interwał każdej serii ustalić przed implementacją.

3. **Schemat tabel, migracje i repozytorium — E8.3 wdrożone, commit `74080a1`** — na podstawie uzgodnionych metryk
   rozpisać konkretne tabele, pola, typy, relacje, klucze unikalne i indeksy.
   Uzgodniony podział: `runs` dla konfiguracji i zakończenia, `metric_samples`
   dla próbek endpointów oraz `transfer_measurements` dla pojedynczych czasów
   transferów, z których SQL wylicza percentyle. Osobno zachować mały, trwały
   manifest planowanych wariantów w `experiment_series`; nie jest historią metryk.
   Bez dodatkowej tabeli
   `write_batches`; deduplikacja działa na stabilnych identyfikatorach rekordów.
   Liczniki zapisanych próbek/bajtów aktualizować w tej samej transakcji tylko
   za nowo wstawione rekordy; retry odczytuje aktualny wynik zamiast naliczać
   tę samą partię ponownie. Definicje miar pozostają wersjonowanym katalogiem
   aplikacji. To podział tabel, nie gotowe DDL; schemat pozostaje stały mimo
   wyboru metryk przez użytkownika.
   Uzgodniony schemat logiczny tabel:
   - `runs`: wewnętrzny `id` BIGINT PK, publiczny `run_id` TEXT UNIQUE,
     seed i wersje, konfiguracja scenariusza/metryk oraz kontekst wykonania JSONB,
     oddzielne execution_status i persistence_status, rzeczywiste czasy startu,
     zakończenia i zapisu, observed_until_ns, limity historii, saved_samples,
     saved_payload_bytes, summary/history_manifest JSONB oraz opcjonalne
     series_id, variant_id i repetition.
   - `metric_samples`: run_db_id FK, sample_seq, endpoint_kind, endpoint_id,
     client_group_id, sample_kind, virtual_time_ns, record_payload_bytes i nullable
     kolumny wybranych metryk z katalogu. PK (run_db_id, sample_seq).
     Obejmuje też `offered_packets_cpu` i `offered_packets_network` jako nullable
     NUMERIC(20,0), na tych samych zasadach co pozostałe liczniki uint64.
     Diagnostyka dodaje nullable `cpu_queue_wait_ns`, `network_queue_wait_ns`,
     `egress_bandwidth_blocked_ns`, `cwnd_blocked_ns`, `rwnd_blocked_ns`,
     `workload_gap_wait_ns`, `data_ack_pending_ns` oraz `base_weight`,
     `proposed_weight`, `applied_weight`. Sumowane czasy oczekiwania pakietów
     traktować jako dokładne liczniki NUMERIC(20,0), z kontrolą zakresu źródła;
     pojedyncze czasy zasobu/nadawcy jako BIGINT w nanosekundach. Wagi są
     DOUBLE PRECISION zgodnie z modelem; niewybrane/niedostępne pola mają NULL.
   - `transfer_measurements`: run_db_id FK, transfer_id, client_id, grupa,
     backend, wynik/powód błędu, observed_at_ns, momenty narodzin klienta,
     rozpoczęcia transferu, zakończenia handshake, końcowego ACK i zakończenia
     klienta, odpowiadające im nullable długości pomiarów oraz record_payload_bytes.
     PK (run_db_id, transfer_id). Jeden końcowy rekord przy zakończeniu klienta
     albo końcu runu, z zachowaniem wcześniej zamrożonych wyników faz transferu.
   - `experiment_series`: series_id TEXT PK, created_at i updated_at TIMESTAMPTZ,
     revision BIGINT oraz wersjonowany manifest JSONB z definicją serii
     i wszystkimi planowanymi wariantami.
     Każdy wpis identyfikuje wariant, seed, powtórzenie, ewentualny run_id,
     osobne statusy wykonania/zapisu oraz znany powód błędu/przerwania.
     Wykorzystać i rozszerzyć istniejący manifest CLI. Lista nie powstaje
     przez wybranie wyłącznie zachowanych rekordów z `runs`.
     Historyczne run_id nie ma kasującego FK do `runs`; usunięcie danych runu
     nie usuwa wpisu planowanej próby. Końcowy status wariantu i podsumowanie
     runu zatwierdzać w jednej transakcji, aby nie rozjechały się po restarcie.
   Czasy wirtualne i długości pomiarów: BIGINT w nanosekundach. cpuUtilization:
   SMALLINT w zakresie 0–100. Liczniki uint64 wymagają dokładnego NUMERIC(20,0)
   z odpowiednimi ograniczeniami zakresu; brak metryki/fazy oznacza NULL.
   Obie tabele pomiarów wskazują na runs.id, z usunięciem kaskadowym.
   Manifest serii jest niezależny od tego kaskadowego usuwania.
   `record_payload_bytes` oznacza rozmiar zakodowanego rekordu używany do
   rozliczania budżetu historii, a nie liczbę bajtów przesłanych przez klienta.
   Minimalny runs powstaje przy Start; batch lub retry nigdy nie odtwarza rodzica.
   Zapisywać okna, jednostki, liczby próbek, pokrycie i podstawę agregacji;
   przewidzieć powiązania serii/wariantów oraz wersję modelu i kontraktu wyniku.
   Zachować wybrane pomiary źródłowe do kwerend i ustalić retencję gotowych
   wyników. Same pary p95/p99 nie wystarczają do połączenia danych z okien
   albo backendów; bazowy wariant agreguje zapisane czasy transferów.
   Dopiero po uzgodnieniu schematu dodać wersjonowane migracje i wydzielone
   repozytorium zapisu/odczytu. Sprawdzić odtworzenie wyniku bez zmiany semantyki.
   Początkowe indeksy: PK/UNIQUE wskazane wyżej oraz indeks Results na
   runs(saved_at DESC, id DESC) WHERE persistence_status = 'success'; historia
   endpointu na metric_samples(run_db_id, endpoint_kind, endpoint_id,
   virtual_time_ns, sample_seq); historia grupy na metric_samples(run_db_id,
   client_group_id, virtual_time_ns, sample_seq) WHERE client_group_id IS NOT NULL.
   Dodatkowe indeksy odczytu wszystkich backendów i filtrów transferów dobrać
   po sprawdzeniu planów zapytań. Nie tworzyć indeksów dla każdej metryki.
   Bez automatycznego CLUSTER po runie. Naturalne dopisywanie koreluje z czasem,
   a indeks B-tree zachowuje porządek kluczy; nie oznacza to fizycznego porządku
   tabeli według endpointu. Ewentualną konserwację ocenić po pomiarach.

4. **Sampler i współdzielony bufor — E8.4 wdrożone, commit `bf37361`; bufor w E8.5** — przekazywanie wybranych pomiarów:
   próbki → nieblokująca kolejka → worker → krótkie transakcje partii historii.
   Jeden współdzielony `SampleBuffer` przechowuje odłączone próbki i jest
   chroniony krótkim mutexem. Producent używa nieblokującego dopuszczenia
   (np. TryLock); zajęta blokada nie może zatrzymać silnika. Worker pobiera
   ograniczoną partię i zwalnia blokadę przed serializacją, SQL i backoffem.
   Opcjonalny nieblokujący sygnał budzi workera; nie kopiuje ponownie próbek.
   Sampler działa w gorutynie właściciela świata: pomiary okresowe w czasie
   wirtualnym oraz początkowe i końcowe klientów, z danymi przechwyconymi przed
   cleanup. Ma harmonogram poza kolejką silnika i osobne liczniki; nie używa
   zwykłego `ScheduleAt` ani nie pomniejsza `MaxEvents`. Runner wywołuje odczyt
   na bezpiecznej granicy czasu wirtualnego, po zdarzeniach modelu tego czasu.
   Worker wykonuje serializację partii i SQL na odłączonych danych.
   Sampler stosuje wybór metryk, bramkę budżetu przed kopiowaniem i wspólny bufor
   o początkowym limicie 16 MiB, dobranym ostatecznie po testach poniżej.
   Wysokie zapełnienie wydłuża interwał, pełny bufor odrzuca nową próbkę
   bez retry. Wyczerpanie budżetu całego runu ucina historię, zachowując wcześniejsze
   dane; symulacja i końcowe liczniki działają dalej. Szczegóły i wyjątki obowiązują
   zgodnie z uzgodnieniami historii powyżej.

5. **Batchowanie i worker zapisu — E8.5 wdrożone, commit `510111d`** — asynchroniczne utrwalanie partii:
   Ustalić granice transakcji, klucze ponowień i kolejność finalizacji względem
   przyjętych partii historii. Ponawiać błędy przejściowe bez duplikowania danych.
   Rozróżnić rekord jednego endpointu od całej tury zbierania; limit liczby partii
   nie zastępuje limitu bajtów. Uzgodnione progi partii: 256 KiB danych,
   1000 rekordów lub 100 ms czasu rzeczywistego od pierwszej próbki w partii.
   Pierwszy osiągnięty próg zamyka partię i zleca jej wysłanie. Limit czasu
   dotyczy oczekiwania na zebranie partii, nie gwarancji zatwierdzenia SQL w 100 ms.
   Licznik czasu restartuje się dla kolejnej niepustej partii; nie wysyłać pustych
   batchy. Kolejna pełna próbka, która przekroczyłaby limit bajtów, rozpoczyna
   następną partię zamiast dzielenia rekordu lub przekraczania rezerwy na kopię.
   Normalny koniec runu, Stop and save i kontrolowany błąd silnika natychmiast
   zamykają ostatnią niepełną
   partię bez oczekiwania na powyższe progi. Worker dalej opróżnia bufor i kończy
   retry po zatrzymaniu silnika; dopiero potem finalizuje wynik. Stop and clear
   zachowuje osobną semantykę anulowania zapisów i usunięcia danych runu.
   Bufory częściowych, oczekujących i wysłanych partii liczą się do wspólnego
   limitu RAM. Wysłana partia pozostaje niezmienna do potwierdzenia zapisu
   albo zakończenia całej ścieżki prób; potem można zwolnić jej payload.
   Retry używa tych samych identyfikatorów, także po niejednoznacznym zerwaniu
   połączenia. Uzgodnić timeouty operacji i ograniczoną liczbę ponowień w locie.
   Partia workera ma własną małą alokację. Samo wycięcie `buffer[X:Y]`, także
   z ograniczeniem capacity, nadal utrzymuje referencję do całej tablicy;
   kopiować wybrany zakres do odrębnej pamięci. Zerować zużyte sloty zawierające
   referencje. Przy rekordach z zagnieżdżonymi slice kopiować także ich dane,
   jeżeli mogłyby utrzymywać dużą alokację lub być później zmieniane.
   Z góry zarezerwować miejsce na kopię batcha we wspólnym limicie bufora:
   pełna kolejka nie może uniemożliwić workerowi utworzenia partii i opróżnienia.
   Uwzględnić chwilowy koszt kopii i pojemności przechowywanych tablic. Celowo
   utrzymywany bufor główny jest dopuszczalny; mały batch nie może utrzymywać
   starej dużej alokacji po jej zastąpieniu. Zapełnienie do sprzężenia zwrotnego
   liczyć z zajętych danych, a nie samej zaalokowanej pojemności pustego bufora.
   Błędy przejściowe: pierwsza próba plus maksymalnie 3 ponowienia z exponential
   backoff i jitterem. Wariant full jitter: losowanie od zera do rosnącego limitu,
   np. 100 ms, 200 ms, 400 ms; bazowy czas pozostaje parametrem do ustalenia.
   Odczekiwanie odbywa się w workerze według czasu rzeczywistego, z RNG oddzielnym
   od strumieni symulacji. Nie blokuje silnika ani nie zmienia czasu wirtualnego.
   Błędy trwałe danych/schematu nie są ponawiane. Po zakończeniu prób rozróżniać
   potwierdzony brak zapisu (luka) i zapis niepewny (mogło dojść do COMMIT).
   Rezerwację można zwolnić tylko przy pewności braku zapisu we wszystkich
   próbach; nie wznawia to historii już zamkniętej z powodu limitu.
   Jeśli choć jedna próba mogła się zatwierdzić bez odpowiedzi, późniejszy
   błąd nie dowodzi, że całej partii nie ma w bazie. Dla niepewnej partii
   zachować rezerwację budżetu, zwolnić payload po zakończeniu lokalnej operacji
   i zapisać niepewność w manifeście. Nie nazywać jej ani na pewno zapisaną,
   ani na pewno brakującą. Nie dodawać osobnej pętli odzyskiwania po 3 retry.
   Gdy błąd dotyczy dokumentu końcowego, pokazać jawny błąd zapisu wyniku.
   Bez nieskończonego retry lub nieograniczonego bufora.
   Zmniejszenie partii nie zastępuje sterowania przeciążeniem ani obsługi błędów.
   Pierwszy wariant: jeden worker obsługujący partie historii i końcowe podsumowania.
   Worker nie odczytuje żywego świata symulacji. Stan „zapisano” oznacza dopiero
   zatwierdzenie zapisu w bazie; oczekiwanie i błąd są osobnymi stanami.

6. **Finalizacja, Stop and clear i restart — E8.6 wdrożone, commit `16acefd`** — cykl życia zapisu:
   Historia może być zapisywana tymczasowo w trakcie biegu, bez trzymania całości
   w RAM. Poprawne zakończenie, Stop and save albo kontrolowany błąd silnika
   zamyka zbieranie, przekazuje
   ostatnią niepełną partię i rozpoczyna finalizację wyniku. Koniec symulacji
   nie oznacza zakończenia zapisu: przycisk dla tego runu jest wyszarzony
   ze stanem „Saving results”, dopóki worker nie rozliczy wszystkich przyjętych
   partii i nie zatwierdzi podsumowania/manifestu. Dopiero wtedy wynik jest gotowy.
   Nie blokować dostępu do wcześniej gotowych wyników w zakładce Results.
   Po zakończeniu prób partia ma status potwierdzonego zapisu, potwierdzonego
   braku zapisu albo zapisu niepewnego. Wynik może być gotowy z jawną luką
   lub niepewnością historii, jeżeli zapis podsumowania i manifestu został
   potwierdzony. Niepewnych partii nie doliczać do potwierdzonej liczby próbek
   ani nie przedstawiać jako pewnych luk. Błąd dokumentu końcowego oznacza
   stan błędu zapisu, a nie nieskończone oczekiwanie.

   Kontrolowany błąd zwrócony przez silnik, np. przekroczenie `MaxEvents`,
   uruchamia zapis częściowego wyniku tą samą ograniczoną ścieżką co zwykła
   finalizacja. Zachować przyczynę błędu, ostatni osiągnięty czas wirtualny
   i faktycznie wykonany stan, nawet gdy zatrzymanie nastąpiło w środku timestampu.
   Nie wykonywać dalszych zdarzeń modelu dla dokończenia pomiarów. Ukończone
   fazy transferów zachowują czasy, a nieukończone pozostają częściowe/NULL.
   Poprawnie zarchiwizowany wynik ma `execution_status = failed` oraz
   `persistence_status = success`; jest widoczny w Results z oznaczeniem błędu
   i zakresem obserwacji. Awaria procesu nie daje gwarancji takiego raportu.
   Stop and clear nadal unieważnia zapis; kontrolowany błąd nie omija tej intencji.

   Stop and clear natychmiast zatrzymuje silnik i sampler, oznacza dany `runId`
   jako odrzucony i zamyka dopuszczanie wszystkich jego zapisów. Unieważnia
   oczekujące partie, opóźnione retry, finalizację i spóźnione aktualizacje UI.
   Anulować zapytanie w locie, lecz nie zakładać, że anulowanie wyklucza COMMIT.
   Usunięcie wszystkich danych runu wykonać asynchronicznie, po uporządkowaniu
   transakcji w locie; późniejszy zapis nie może odtworzyć rekordu runu,
   próbek ani podsumowania. Zadania zapisu nie tworzą ponownie usuniętego rodzica.
   Czyszczenie ma osobny, niegubiony zamiar sterujący, niezależny od pełnego
   bufora próbek. Dopiero zatwierdzone usunięcie oznacza „cleared”; wcześniej
   pokazywać „Clearing”, a po ostatecznym błędzie jawny błąd czyszczenia.
   Stan zapisu/usunięcia jest przypisany do `runId`, również gdy działa już nowy run.
   Przy starcie backendu usuwać wszystkie runy bez potwierdzonego sukcesu zapisu,
   razem z ich próbkami, pomiarami transferów i pozostałymi danymi roboczymi.
   Warunek obejmuje każdy stan inny niż `success`, także brak statusu/NULL.
   `success` oznacza stan utrwalenia, oddzielny od wyniku wykonania symulacji:
   poprawnie zapisany Stop and save, nieudane transfery, jawne luki i niepewne
   partie historii oraz zarchiwizowany kontrolowany błąd silnika nie kwalifikują
   gotowego wyniku do usunięcia.
   Cleanup usuwa dane nieutrwalonego runu, ale zachowuje manifest serii
   i wpis planowanego wariantu. Przed usunięciem utrwalić znany błąd zapisu;
   jeśli po restarcie pozostał tylko niekońcowy status, oznaczyć przerwanie
   z nieznanym ostatecznym wynikiem zamiast zgadywać przyczynę.
   Warianty, których nie uruchomiono, pozostają niewykonane. Zachowane, poprawnie
   sfinalizowane runy są źródłem potwierdzonego stanu zapisu; sprawdzić je przed
   oznaczeniem poprzednio aktywnych wpisów jako przerwane.
   Sukces zapisu zatwierdzać atomowo z końcowym manifestem i podsumowaniem,
   po rozliczeniu przyjętych partii. Niedokończonych zapisów nie wznawiamy po
   restarcie. Czyszczenie jest idempotentne i poprzedza dopuszczanie nowych
   zapisów; błąd lub niepewne zatwierdzenie czyszczenia oznacza niedostępność
   magazynu do czasu skutecznego ponowienia, bez SQL w gorutynie silnika.
   Końcowy dokument podsumowania przechodzi oddzielną, ograniczoną ścieżką,
   chronioną przed nadpisaniem przez historię. Ustalić globalny limit oczekujących
   wyników, zachowanie przy braku miejsca, zamykaniu aplikacji i retry. Niezlecony
   lub niezatwierdzony zapis ma jawny status błędu/oczekiwania; bez oczekiwania silnika.

7. **Pomiary i agregacje SQL — E8.7 wdrożone, commit `2fef533`** — rejestrować poszczególne czasy przy
   odpowiednich zdarzeniach transportu, dokładnie raz i z zachowaniem wyniku
   po sprzątnięciu endpointu/mapowania. Retransmisje są częścią czasu transferu,
   a powtórzony ACK nie dodaje kolejnego zakończonego pomiaru.
   Bazowy wariant: wyliczać p95/p99 jako agregację SQL z zapisanych czasów
   pojedynczych transferów; jeden pomiar danego rodzaju na transfer, a nie na
   każdy okresowy snapshot. Model już wylicza czasy handshake/payloadu/do ACK;
   trzeba utrwalić ich wartości, wynik, identyfikatory i czas zdarzenia.
   Rekordy pomiarów przekazywać na bieżąco przez ten sam ograniczony bufor
   i worker co próbki endpointów. Nie budować osobnej nieograniczonej listy
   do zapisu na końcu; aktywnych klientów końca runu obsługiwać porcjami,
   z kontrolą wspólnego budżetu przed alokacją rekordu.
   P99 oznacza wartość progową; lista najwolniejszego 1% to odrębny widok.
   Próbki stanu endpointu nie zastępują rozkładu czasów transferów. Przy utracie
   pomiarów raportować liczebność i pokrycie: percentyl dotyczy zapisanej populacji.
   Obliczać p95/p99 z zapisanych pomiarów źródłowych, bez średnich czasów,
   p95 kolejnych snapshotów ani średniej percentyli backendów. `AVG` pozostaje
   prostą średnią z dostępnych próbek; `SUM` i miary pochodne stosują właściwą
   semantykę liczników. Rozdzielić okna historii od podsumowania całego runu.
   Brak próbek oznacza brak wyniku. Nieukończone transfery nie dostają czasu 0;
   błędy, timeouty i transfery w toku raportujemy obok percentyli ukończonych.
   Udostępnić nowe percentyle w kontrakcie końcowych Results i eksportu,
   po finalizacji zapisu. Nie dodawać ich do live UI ani nie uzależniać
   kompletności pomiarów od dostarczenia każdej ramki WebSocket.

8. **API, wykresy i eksport — E8.8 wdrożone, commit `7c11f4a`** — zlecanie zapisu, jego status, lista wyników
   i szczegóły. Wejście w Results/szczegóły runu pobiera tylko małe agregacyjne
   podsumowanie gotowego wyniku. Przycisk danego wyniku pozostaje nieaktywny
   podczas „Saving results”, mimo zakończenia silnika. Rozróżnić gotowość wyniku,
   niepełną historię oraz błąd zapisu; wyświetlać również stan czyszczenia.
   Dodatkowe dane pobierać dopiero po otwarciu odpowiedniego
   selecta lub rozwinięciu panelu; nie pobierać całej historii przy wejściu na stronę.
   Podczas pobierania pokazywać skeleton loading, a brak danych i błąd jako osobne
   stany. Brak danych daje pusty wykres `NO DATA` z konkretną przyczyną według
   katalogu powyżej. Procent strat wymaga obu odpowiadających sobie liczników;
   brak wybranego mianownika nie jest wynikiem 0%. Nie pobierać niewybranych
   metryk w próbie uzupełnienia brakującej historii.
   Żądanie wskazuje run, endpoint/grupę, metryki, zakres czasu i rozdzielczość;
   odpowiedź pozostaje ograniczona do potrzeb aktualnego widoku.
   Zmiana wyboru unieważnia wcześniejsze żądanie; spóźniona odpowiedź nie nadpisuje
   aktualnego panelu. Zamknięcie panelu/zmiana runu przerywa niepotrzebne pobieranie.
   Cache, jeżeli użyty, ma klucz zawierający cały zakres żądania.
   Dodać nowe p95/p99 do końcowych Results: czytelne nazwy miar,
   jednostki, okna i liczby próbek, wraz z wykresami w czasie wirtualnym.
   Wykresy tych percentyli analizujemy po runie; nie aktualizujemy ich na żywo.
   JSON/XLSX zachowują te same wartości i semantykę co backend oraz baza.
   Zachować odrębność dotychczasowego p95 życia połączeń; stare wyniki bez
   nowych pomiarów pokazują ich brak. Przejście z localStorage, wersjonowanie
   kontraktu wyników i ewentualny import starych rezultatów ustalić przed zmianą.

9. **Diagnostyka ograniczeń transferu — E8.9 wdrożone, commit `26df200`** — rejestrować w czasie wirtualnym
   oczekiwanie na CPU i w kolejkach łączy oraz ograniczenia nadawcy przez
   `cwnd`, `rwnd`, odstępy ruchu ze scenariusza oraz oczekiwanie na ACK danych.
   Użyć jawnych pól diagnostycznych katalogu samplera powyżej i historii
   `baseWeight`/`proposedWeight`/`appliedWeight`; dostępność zależy od konfiguracji
   zapisu. Oczekiwania na ACK nie przedstawiać jako dowodu straty pakietu;
   zestawiać je z retransmisjami i RTO.
   Pokazać raport per zasób/backend/grupę i okno: gdzie, jak długo i z jakim
   obciążeniem ruch czekał. Rozróżnić oczekiwanie od transmisji, podróży pakietu
   i obróbki. Określić nakładanie się przyczyn; nie sumować ich bezpośrednio
   do całkowitego czasu transferu ani nie utożsamiać czasu zablokowania
   przez `cwnd` z dowodem, że samo zwiększenie okna poprawi wynik.
   Potwierdzać diagnozy kontrolowanym porównaniem po zmianie jednego zasobu
   lub parametru. Pierwszy wariant to czytelne liczniki i raport; szczegółowy
   ślad jest opcjonalny, bez obowiązkowego logowania każdego pakietu.
   Pomiary opisują modelowaną sieć; profilowanie programu i jego optymalizacja
   pozostają w E9. Dane diagnostyczne trafiają do Results, bazy i eksportów.

10. **Serie eksperymentów i ich porównywanie — E8.10 wdrożone, commity `01e3550` i `e93136e`** — rozbudować istniejący runner
   serii, zamiast tworzyć drugi niezależny mechanizm. Definicja eksperymentu
   określa macierz scenariusz × algorytm LB × polityka wag × obciążenie × seed
   oraz powtórzenia. Każdy wariant zachowuje identyfikator serii, wariantu,
   runu, faktyczną konfigurację, seed i wersję modelu/polityki.
   Przed pierwszym wariantem utrwalić kompletny plan serii i wpisy wszystkich
   prób, również jeszcze nieuruchomionych. Nie wykonywać SQL w gorutynie DES;
   metadane serii mają ograniczoną ścieżkę sterującą, której nie wypiera pełny
   bufor próbek. Oczekiwanie na zapis planu poprzedza uruchomienie modelu.
   Rozróżnić brak wykonania, trwające wykonanie, błąd modelu, błąd zapisu,
   anulowanie/odrzucenie oraz zapisany wynik. Po restarcie zachować ostatnie
   potwierdzone informacje; brak potwierdzenia końca nie oznacza sukcesu ani
   konkretnego błędu. Nie dodawać automatycznego wznawiania serii w E8.
   Stop and clear usuwa próbki i run, zachowując w serii oznaczenie odrzuconej
   próby, bez odnośnika do usuniętego raportu. API/Results/eksport pokazują
   pełną listę, także bez dostępnego raportu.
   Aktualizacje wpisów dopasować do series_id, wariantu/powtórzenia i run_id;
   spóźniona odpowiedź starej próby nie może nadpisać nowszej.
   Zapisy manifestu serializuje worker; rewizja chroni cały dokument JSONB
   przed nadpisaniem starszą wersją. Przed uruchomieniem ograniczyć liczbę
   planowanych prób i rozmiar manifestu. Błąd utrwalenia planu serii daje jawny
   błąd przed pierwszym Start, bez uruchamiania wariantów z niezapisanym planem.
   Zachować wspólne wejścia zewnętrzne i stabilne strumienie RNG, aby zmiana
   polityki nie zmieniała po cichu generowanego ruchu. Sam zgodny seed nie
   dowodzi równoważności obciążeń; straty pakietów, kolejki i reakcje TCP mogą się różnić
   jako wynik decyzji i nie wymagają sztucznego zrównania między wariantami.
   Zestawić wyniki w tabelach i wspólnych wykresach: powodzenie transferów,
   goodput, p95/p99, zasoby, diagnostyka i stabilność wag. Wyliczać różnice,
   rozrzut i przedziały ufności na poziomie niezależnych runów/seedów,
   z porównaniem sparowanym przy wspólnych warunkach wejściowych.
   Kolejne snapshoty jednego runu ani ponowienie tego samego seedu nie są
   nowymi niezależnymi realizacjami losowości modelu. Powtórzenia pomiarów
   wydajności programu są osobnym zagadnieniem w E9. Nie wyliczać globalnego p99 przez
   uśrednienie p99 runów; statystyka per-run i łączny rozkład to osobne wyniki.
   Uwzględniać nieudane i przerwane przebiegi oraz kompletność danych,
   zamiast pozostawiać w porównaniu wyłącznie sukcesy. API, Results i eksport
   udostępniają analizę A/B oraz całych serii z czytelną podstawą porównania.

11. **Testy poprawności — E8.11 wdrożone, commit `b070bf2`** — wykonywać testy przy każdym etapie; ten punkt zbiera
   przekrojowe warunki odbioru. Znane zestawy czasów z oczekiwanym p95/p99, granice
   okien, globalne agregaty vs backendy, brak próbek, retransmisje, timeouty
   i Stop z częściowym wynikiem. Sprawdzić niezależność od interwału UI oraz
   utraty/powtórzenia snapshotów, zapis/odczyt i zgodność wykresów/JSON/XLSX.
   Testy procentów odrzuceń uwzględniają SYN/FIN/ACK i ruch kontrolny, zgodność
   zakresu licznika prób z odrzuceniami oraz wykluczenie niepakietowych zadań CPU.
   Testy braku danych sprawdzają niewybraną metrykę/endpoint, brak wymaganego
   mianownika, brak lub zbyt mało próbek w zakresie i brak prób obsługi przez
   wybrany zasób. UI pokazuje `NO DATA`
   z właściwą przyczyną; faktyczne zero, ładowanie i błąd zapytania są odrębne.
   Częściowa historia zachowuje punkty, a odpowiedź i eksport nie fabrykują zer.
   Dla workera sprawdzić ponowienia, niedostępność bazy i pełną kolejkę.
   Obowiązkowo rozdzielić dwie ścieżki: odrzucenie próbki przy pełnym buforze
   nie uruchamia retry ani zapisu SQL; błąd bulk zapisu uruchamia limitowane retry.
   Test pełnego bufora sprawdza natychmiastowy wynik odmowy, brak kosztownego
   zbierania przy zerowym budżecie, licznik pominięć, limit RAM i dalszy postęp silnika.
   Sprawdzić wspólny bufor i budżety dla obu tabel: mieszanina próbek endpointów
   i pomiarów transferów, wiele krótkich klientów przy wyłączonych wykresach
   oraz końcowe pomiary dużej liczby nadal aktywnych klientów. Żadna z tych
   ścieżek nie omija limitów ani nie tworzy nieograniczonej tablicy końcowej.
   Test własności partii: ponowne użycie/czyszczenie pamięci kolejki nie zmienia
   danych przekazanych workerowi. Sprawdzić niezależność zagnieżdżonych danych
   i możliwość pobrania batcha z pełnej kolejki dzięki zarezerwowanemu miejscu.
   Osobno sprawdzić każdy próg batchowania: 256 KiB, 1000 rekordów i 100 ms
   rzeczywistych. Testy granic obejmują stan tuż przed progiem i jego osiągnięcie,
   brak podziału rekordu, reset timera i brak pustych zapisów. Koniec runu lub
   Stop and save opróżnia również niepełną partię przed czasowym progiem;
   samo zakończenie silnika nie zatrzymuje workera.
   Test sprzężenia zwrotnego sprawdza podwojenie interwału, ograniczenie częstości
   decyzji, histerezę i powrót do interwału bazowego bez zmiany czasu symulacji.
   Test izolacji pomiarów porównuje ten sam scenariusz i seed ze sterowaniem
   wirtualnym przy wyłączonej historii, częstym próbkowaniu oraz pełnym
   buforze/niedostępnej bazie: te same
   pakiety, stany TCP, RNG, liczba i kolejność zdarzeń modelu oraz czas i powód
   zakończenia. Niski `MaxEvents` ma kończyć model w tym samym miejscu;
   próbkowanie nie wyczerpuje tego limitu i nie przydziela ID zdarzeń modelu.
   Sprawdzić pomiar po całym timestampie, także ze zmianą konfiguracji,
   oraz brak przedłużania modelu wyłącznie przez zaplanowane pomiary.
   Nie przedstawiać pomiaru przerwanego w środku timestampu błędem silnika
   jako pełnej próbki okresowej; nie wykonywać dalszych zdarzeń modelu dla
   dokończenia pomiaru. Końcowe podsumowanie zachowuje status błędu.
   Test budżetu całego runu sprawdza oba limity, rezerwacje kolejkowanych partii
   i liczników saved dopiero po COMMIT. Potwierdzone osiągnięcie któregokolwiek
   limitu zamyka przyjmowanie i czyści oczekujący RAM tylko tego runu, zachowując
   wcześniejsze dane w bazie i postęp silnika. Nie zwalniać pamięci używanej
   przez SQL w locie. Test limitu 10 próbek przy batchu 1000 wymusza częściowy
   zapis, a nie wyczyszczenie wszystkich danych na etapie rezerwacji.
   Sprawdzić, że retry/deduplikacja nie nalicza danych dwukrotnie, żadne partie
   nie przekraczają limitów i historia nie wznawia się po zwolnieniu RAM.
   Nie przyjmować próbek brzegowych ani rekordów transferów po odcięciu.
   Sprawdzić metadane przyczyny
   i czasu odcięcia oraz brak interpolacji brakującego ogona na wykresie.
   Obowiązkowy test krótkotrwałego klienta bez przeciążenia: 10 ms życia przy
   interwale 50 ms daje próbkę początkową i końcową z ostatnimi licznikami,
   bez oczekiwania na tick.
   Sprawdzić przechwycenie danych przed cleanup, brak powtórzonego zakończenia,
   kolejność przy wspólnym timestampie i pełny bufor także dla próbek brzegowych.
   Sprawdzić, że pomiar czasu transferu jest pojedynczy, niezależny od liczby
   snapshotów i kończy się na ACK danych, nie na późniejszym zamknięciu TCP.
   Sprawdzić transfer zakończony przed długim FIN/TIME_WAIT: nowe p95/p99 są
   dostępne dopiero w końcowych Results, lecz mierzą fazę do końcowego ACK,
   bez doliczenia zamykania. Koniec runu z nieukończoną fazą zachowuje jej NULL,
   a wcześniejsze ukończone fazy zachowują poprawne czasy.
   Backoff i jitter testować bez rzeczywistego usypiania, z kontrolowanym zegarem
   i źródłem losowania: rosnące granice opóźnień, jitter w dozwolonym przedziale,
   pierwsza próba plus maksymalnie 3 ponowienia, przerwanie po sukcesie,
   brak retry błędów trwałych i właściwy stan po wyczerpaniu prób.
   Sprawdzić niezmienność identyfikatorów partii i brak duplikatów po ponowieniu
   już zatwierdzonego zapisu z utraconym potwierdzeniem. Oczekujące retry i partie
   w locie zajmują budżet RAM do potwierdzenia lub jawnego zakończenia błędem.
   Test niepewnego COMMIT: limit 1000 próbek, partia 700 zapisana bez odpowiedzi,
   wszystkie 3 retry bez potwierdzenia. Payload można zwolnić, ale budżet pozwala
   przyjąć najwyżej kolejne 300 próbek; manifest oznacza niepewne 700 osobno
   od potwierdzonego zapisu i luk. Sprawdzić też wariant, w którym niepewne 700
   faktycznie nie zostało zapisane: rezerwacja nadal pozostaje, bez przekroczenia
   limitu i bez nieskończonych prób. Późniejszy rollback nie usuwa niepewności
   wcześniejszej próby.
   Potwierdzony brak zapisu we wszystkich próbach zwalnia rezerwację i daje
   jawną lukę. Nie wykonywać piątej próby; niepewna partia nie blokuje finalizacji
   potwierdzonego manifestu oznaczającego niepewność historii.
   Zegar i RNG workera pozostają oddzielone od czasu i strumieni RNG modelu.
   Test zakończenia z zaległymi partiami: silnik jest zakończony, przycisk runu
   pozostaje nieaktywny do rozliczenia historii i zatwierdzenia manifestu.
   Trwały błąd historii daje gotowy wynik z lukami; błąd podsumowania daje błąd,
   bez wiecznego stanu zapisywania i bez blokowania wcześniejszych wyników.
   Testy Stop and clear: kolejka pusta/pełna, częściowa partia, oczekiwanie na
   jitter, SQL w locie i COMMIT z utraconym potwierdzeniem. Silnik zatrzymuje się
   bez oczekiwania, a po zatwierdzonym usunięciu retry lub finalizacja nie
   przywraca żadnych danych runu ani jego widoczności w UI.
   Sprawdzić wyścig Clear z utworzeniem runu i końcowym manifestem, opóźnione
   odpowiedzi Ready, błąd usuwania oraz izolację od następnego runu.
   Test startowego czyszczenia obejmuje runy z zapisem zakończonym sukcesem,
   nieukończonym, błędnym i bez statusu. Usunąć wszystkie dane powiązane tylko
   z runami bez sukcesu utrwalenia; zachować zapisany Stop and save oraz wynik
   z nieudanymi transferami lub świadomie niepełną historią. Sprawdzić ponowny
   start/idempotencję i odmowę nowych zapisów przy niepotwierdzonym czyszczeniu.
   Test częściowego wyniku po `MaxEvents`: zapis kończy się sukcesem,
   execution_status zachowuje błąd, Results pokazuje zakres obserwacji,
   a restart nie usuwa raportu. Nie wykonywać dodatkowych zdarzeń modelu.
   Osobno błąd zapisu takiego raportu podlega zwykłemu cleanup; informacja
   o planowanej próbie i znanych błędach pozostaje w manifeście serii.
   Test serii A/B/C: A zapisany, zapis B zawodzi, C nie uruchomiono.
   Po restarcie A zachowuje raport, nieukończone dane B są usunięte,
   ale lista nadal pokazuje A, B i C z właściwymi statusami. Sprawdzić też
   przerwanie bez znanej przyczyny, utratę potwierdzenia końcowej transakcji,
   Stop and clear, brak manifestu przed pierwszym Start i spóźnione aktualizacje.
   Cleanup runu nie kasuje planu serii ani nie oznacza jej pełnego wykonania.
   Dla diagnostyki sprawdzić kontrolowane ograniczenie CPU/łącza/okna TCP
   i nakładające się przyczyny. Dwa pakiety czekające po 3 ms mają dać 6 ms
   sumy kolejki; trwające oczekiwanie jest widoczne już w próbce pośredniej.
   Zadania raportowania/sterowania nie zwiększają czasu oczekiwania pakietów.
   Osobno sprawdzić czas blokady wspólnego egress, `cwnd`, `rwnd` i odstęp ruchu;
   czas oczekiwania na ACK rośnie też przy zwykłym RTT bez retransmisji.
   Wybrane wagi odzwierciedlają bazę/propozycję/zastosowanie w LB, także przy
   drain i zmianach zdrowia. Odczyt samplera nie zmienia tych wartości.
   Sprawdzić NULL/`NO DATA`, dobór pól i budżet bajtów nowych kolumn;
   nie obiecywać pełnego logu zmian wag między próbkami.
   Dla serii sprawdzić macierz, izolację runów,
   powtarzalność i agregację również niepowodzeń.
   Po uruchomieniu pełnej ścieżki zapisu dobrać rozmiar bufora na podstawie
   testów różnych workloadów: wielu krótkich transferów, 50 tys. długotrwałych
   klientów, burstów oraz opóźnionej/niedostępnej bazy. Porównać np. 16, 32
   i 64 MiB oraz wariant górnego limitu 128 MB (128 000 000 bajtów).
   Zanotować zajętość bufora, pominięte rekordy obu typów, zmiany interwału,
   tempo zapisu, czas opróżniania i narzut na wykonanie symulacji. Wybrać
   najmniejszy rozmiar zapewniający rozsądne pokrycie w typowych obciążeniach;
   większy bufor nie rozwiązuje trwałego przeciążenia. Zaktualizować stałą
   backendu i dokumentację po pomiarach. Rozmiar pozostaje wewnętrzny i nigdy
   nie przekracza 128 MB; nie jest ustawieniem użytkownika ani adaptacją w locie.
   To dobór limitu pamięci E8; szersze benchmarki narzutu,
   profilowanie i optymalizacje sekwencyjne należą do E9. PDES jest w Future Work.

Sama kolejka w RAM nie zapewnia odzyskania oczekującego zapisu po awarii procesu.
Po restarcie zachowujemy wyłącznie poprawnie sfinalizowane wyniki w bazie;
niedokończone dane czyścimy według powyższej reguły, bez odzyskiwania kolejki
z dysku. To plan etapów, bez wyboru biblioteki ani końcowego podziału na commity;
w tej aktualizacji nie dodajemy bazy ani mechanizmu zapisu.
E7 może wcześniej używać istniejących obserwacji do sterowania i treningu;
docelowe p95/p99 z E8 rozszerzają pomiary, nie tworzą zależności blokującej E7.

### Epic 9: benchmarki, profilowanie i optymalizacje sekwencyjne — aktualizacja 2026-12-01

Cel: zmierzyć koszty od pojedynczych operacji po całą aplikację, usunąć faktyczne
wąskie gardła w obecnym silniku sekwencyjnym. Optymalizacja
zachowuje szczegółowość i wyniki modelu; wyłączenie mechanizmu TCP lub metryk
jest osobnym wariantem eksperymentu, a nie przyspieszeniem tej samej pracy.

**Rejestr wykonanych prac — 2026-12-02:** pełna historia decyzji, kompromisów,
pomiarów, cofniętych prób i aktualnych statusów jest w
[rejestrze decyzji optymalizacyjnych](#e9-rejestr-decyzji). Starsze opisy pomiarów
zachowują kontekst swoich kampanii; nie zastępują bieżącego statusu rejestru.

Benchmarki regresji i prace optymalizacyjne rozpoczynamy w E9 po E8,
zgodnie z ustaleniem autora. Wcześniejsze epiki zachowują testy poprawności
i analizę modelowanego systemu, bez osobnego etapu przedwczesnej optymalizacji.

1. **Metodyka i punkt odniesienia** — ustalić scenariusze, seedy i granice
   pomiaru. Zapisywać rewizję kodu, aktywne mechanizmy, wersje Go/OS, sprzęt,
   ustawienia runtime/GC oraz tryb native/Docker. Rozdzielić start i rozgrzewanie
   od pracy ustalonej; wykonywać powtórzenia i raportować rozrzut.
   Obok czasu całego przebiegu mierzyć pakiety i zdarzenia modelu na sekundę,
   czas rzeczywisty na jednostkę czasu wirtualnego, potwierdzony payload,
   alokacje, GC, pamięć i wykorzystanie CPU. Porównywać tę samą pracę oraz
   poprawność wyniku, a nie wyłącznie większą liczbę pakietów na sekundę.
2. **Mikrobenchmarki** — przygotować `testing.B` i pomiar alokacji dla kolejki
   zdarzeń, planowania/anulowania timerów, kolejek pakietów, buforów TCP,
   obsługi ACK/SACK, wyboru backendu i samplerów. Dobierać realistyczne rozmiary
   oraz przypadki zwykłe i przeciążone. Mikrobenchmark określa koszt operacji;
   jej udział w całym przebiegu potwierdza profil wykonania.
3. **Benchmarki większych fragmentów** — mierzyć ścieżki łączące komponenty:
   klient/TCP, łącze i kolejkę, ingress/egress, obsługę CPU, forwarding,
   obserwacje i decyzje control plane oraz budowę/serializację snapshotów.
   Rozdzielić testy poprawności od pomiarów czasu, z weryfikacją wykonanej pracy.
4. **Pełne przebiegi i aplikacja E2E** — osobno czysty headless silnika,
   backend z telemetrią oraz pełny frontend → API → symulacja → WebSocket →
   Results → PostgreSQL. Uwzględnić narzut kontrolera/RL i różne częstotliwości
   obserwacji, UI oraz zapisu. Mierzyć czas samej symulacji i czas do wyświetlenia
   wyniku oraz potwierdzenia zapisu w bazie, wraz z opróżnieniem kolejki workera.
   Przebieg E2E kończy się po tych potwierdzeniach, nie po samym końcu DES.
   Sprawdzać również responsywność UI, pamięć, opóźnienia publikacji i writerów.
5. **Profilowanie Go i Windows** — użyć `pprof` dla CPU, heap/allocs,
   goroutine, blokad i mutexów oraz `runtime/trace` do analizy GC, oczekiwania
   i pracy gorutyn. Dodać czytelne regiony etapów, bez stałego śledzenia każdego
   pakietu w zwykłym przebiegu. Na Windows użyć ETW przez WPR/WPA lub xperf;
   sprzętowe liczniki PMU badać według dostępności platformy. Osobno profilować
   pracę przeglądarki i bazy. Profile zbierać w oddzielnych przebiegach
   diagnostycznych; bazową wydajność mierzyć bez instrumentacji i ustalić jej
   narzut. Pomiar czasu nie jest automatycznie pomiarem cykli/instrukcji CPU.
6. **Optymalizacje sekwencyjne** — poprawiać koszty wskazane przez profile:
   alokacje i GC, układ danych, zbędne kopiowanie, powiadomienia, wyszukiwanie,
   agregację i serializację. Każda zmiana ma pomiar przed/po, test poprawności
   i sprawdzenie większego przebiegu. Szybsza operacja nie może pogorszyć
   końcowego czasu aplikacji ani zmienić semantyki modelu.
7. **Stałe śledzenie regresji** — powtarzalne uruchomienia mikrobenchmarków,
   benchmarków komponentów i E2E, z wynikami w `perf-results.md` i artefaktami
   profili. Wprowadzić kontrolę regresji z uwzględnieniem rozrzutu i środowiska;
   progi ustalać z pomiarów. Potwierdzić, że zysk lokalny utrzymuje się w całej
   aplikacji i przy różnych profilach obciążenia.

Powyższe punkty określają zakres całego E9, nie listę nadal niewykonanych zmian.
Część dotycząca profilowania i optymalizacji packet flow została zrealizowana;
statusy poszczególnych decyzji określa rejestr na końcu dokumentu. Pełne E2E
aplikacji i pomiary mikroarchitektury pozostają osobnymi zadaniami.
E9 obejmuje zakresy 46–47 i następuje po E8; zewnętrzna walidacja naukowa
nie blokuje pomiarów ani optymalizacji.
Testy zgodności zachowania są wymagane przez cały etap. Cały model wykonuje
nadal jedna gorutyna właściciela. Podział pod równoległość, jego prototypy
i pomiary skalowania są poza E9, w Future Work.

Źródła narzędzi: [diagnostyka Go](https://go.dev/doc/diagnostics),
[benchmarki testing](https://pkg.go.dev/testing#hdr-Benchmarks),
[`runtime/trace`](https://pkg.go.dev/runtime/trace),
[WPR/WPA i ETW](https://learn.microsoft.com/en-us/windows-hardware/test/wpt/windows-performance-recorder),
[liczniki PMU w Windows](https://learn.microsoft.com/en-us/windows-hardware/test/wpt/recording-pmu-events).

## Aktualny konsensus — aktualizacja 2026-12-05

The packet simulator includes byte-oriented TCP, windows, RTT/RTO, classic
congestion algorithms, SACK/ECN/delayed ACK, host CPU resources, temporal
configuration, control-plane/health traffic and result recording. The transport
and network stages 1–8 above add optional Window Scaling, PRR, BBRv1, sojourn AQM,
DRR/WFQ and explicit forwarding/interface profiles. Stage 9 records agent reviews,
tests and documentation; the user's final manual code review remains pending.

Default behavior stays NAT/shared/FIFO with classic recovery, scaling off and
zero CPU cost unless configured. Shared RX and the abstract forwarding grant
remain different resources. Separate full-duplex NICs explicitly add physical
TX serialization before access links and per-interface qdiscs, without adding
CPU work. Mode and profile define which resources a packet actually uses.

The language references document effective defaults, supported combinations and
fallbacks. They do not establish equivalence to Linux TCP/IPVS. Stage 10's ns-3
comparison and external calibration are deferred. RSS/NAPI, drivers, offloads,
PDES, alternate fidelity models and adapters remain outside the current block.
Historical descriptions below retain the behavior of their original commits;
the current stage table and implemented profile sections take precedence.

### Rozdzielenie odpowiedzialności — wdrożone 2026-10-25

Zaakceptowany podział implementacji własnego symulatora został wdrożony:

- `internal/simulation` buduje świat, planuje przyjścia klientów, utrzymuje
  okablowanie i RNG, wykonuje typowane operacje oraz próbkuje pomiary w czasie
  wirtualnym. `engine` nadal odpowiada wyłącznie za kalendarz zdarzeń i zegar;
  modele endpointów, sieci i balancera zachowują lokalne fakty pomiarowe.
- Aplikacja w głównym pakiecie odpowiada za Start/Stop, admission, lifecycle,
  obsługę komend, pacing i pomiar czasu wykonania programu.
- `internal/presentation` odczytuje uporządkowane wartości synchronicznie,
  składa agregaty i mapuje je na istniejące snapshoty oraz raport CLI. Jeden
  odczyt klienta obsługuje węzeł, szczegóły routingu i wyniki transferów;
  definicje topologii powstają dopiero przy zmianie rewizji i pozostają niezmienne.
- `http/contract` zawiera obecne DTO i komendy HTTP/WS/CLI bez zależności
  od modeli. HTTP i obiekt publikacji dostarczają gotowe dane; definicja rewizji
  trafia do cache przed odpowiadającą jej ramką, a wolny odbiorca dostaje
  najnowszą pełną próbkę.

Podział zachowuje dotychczasowy model TCP, kolejność i liczbę zdarzeń, czas
wirtualny oraz formaty JSON/API/CLI. Nie wprowadza modelu CPU/hosta, poprawek
TCP ani PDES. Wydzielony kontrakt opisuje bieżący frontend i CLI; wspólny
kontrakt control plane oraz adaptery innych balancerów są odłożone do Future,
poza aktualną listą commitów.

Sprawdzenie zgodności: porównano siedem uruchomień starej i nowej wersji
(pusty transfer, payload, straty, fale klientów, brak backendów, limit zdarzeń
i routing losowy). Raport CLI, snapshot, definicja i topologia były identyczne,
łącznie z liczbą zdarzeń; czas wykonania ustalono na zero na potrzeby porównania.
Przeszły testy Go, `go vet`, build i 101 testów frontendu wraz z TypeScript,
lintem i buildem. `go test -race` nie uruchomił się w tym środowisku z powodu
braku kompilatora `x86_64-w64-mingw32-gcc`.

### Commit 4: runner pełnego scenariusza JSON z CLI

`-scenario plik.json` uruchamia ten sam dokument co frontend, bez HTTP/WS
i bez pacingu. Walidacja oraz normalizacja korzystają z pakietu `scenario`,
z zachowaniem dokładnych liczb całkowitych, profili i nadpisań.
`-output wynik.json` zapisuje raport do nowego pliku; bez tej opcji raport
trafia na stdout. Istniejące pliki raportu i trace nie są nadpisywane.

Raport ma osobną wersję formatu, status, ewentualny błąd, manifest i dotychczasowy
wynik CLI. Manifest zachowuje oryginalny kanoniczny scenariusz i jego SHA-256,
profil `tcp-sliding-window-v1`, efektywny tryb headless/speed 0, informację
o trace oraz metadane Go, buildu i platformy. Oryginalna wartość speed pozostaje
w zapisanym scenariuszu; wymuszenie trybu bez pacingu jest jawne.

Błędy wejścia nie tworzą raportu. Limit zdarzeń kończy proces niezerowym kodem
z raportem `failed` i częściowym wynikiem, a anulowanie analogicznie zapisuje
`cancelled`. Stan `finished` oznacza dojście do końca eksperymentu, nie sukces
każdego transferu. `WallTime` zachowuje granicę headless: po konstrukcji świata
do końca wykonania runnera, bez przygotowania wejścia i kodowania raportu.

Flagi ustawień scenariusza nie mogą nadpisywać dokumentu JSON. W trybie
pojedynczego uruchomienia dozwolone są opcje procesu `-scenario`, `-output`,
`-headless` i `-trace`; osobne opcje serii opisuje commit 5 poniżej.
Dotychczasowy tryb `-headless` z prostymi flagami i jego format wyniku pozostają.
Ten zakres umożliwia testy E2E pełnego uruchomienia z pliku i jest podstawą
runnera wielu powtórzeń z commita 5.

Sprawdzenie: testy E2E uruchamiają zbudowany program i obejmują powtarzalność,
dokładny seed, profile i nadpisania, zapis plików, trace, błędy wejścia,
częściowy wynik przy limicie zdarzeń oraz dotychczasowy tryb headless.
Osobno sprawdzono raport po anulowaniu. Przechodzą `go test ./...`, `go vet ./...`
i build; uruchomiony z pliku preset referencyjny ukończył wszystkie 16 transferów.

### Commit 5: runner serii eksperymentów

`-scenario plik.json -seeds '1,2,3' -output-dir nowy-katalog` wykonuje serię
niezależnych uruchomień. Dokument wejściowy jest wczytywany raz; każdy seed
otrzymuje świeży świat i własny raport w dotychczasowym formacie, np.
`run-0001.json`. Seria działa sekwencyjnie, bez pacingu. Plik źródłowy pozostaje
bez zmian, a manifest i SHA-256 każdego raportu uwzględniają faktycznie użyty seed.

Lista przyjmuje dokładne wartości `int64` zapisane dziesiętnie, ze znakiem
i opcjonalnymi odstępami wokół elementów. Kolejność oraz powtórzenia są
zachowane. Nie dodajemy zakresów ani automatycznej liczby powtórzeń.
`-seeds` oraz `-output-dir` wymagają siebie nawzajem i `-scenario`; `-output`
i `-trace` nie są obsługiwane dla serii. Katalog wynikowy musi być nowy,
z istniejącym rodzicem. Walidacja wszystkich seedów i scenariusza poprzedza
tworzenie katalogu.

`index.json` zapisuje postęp i jest aktualizowany przed oraz po przebiegach.
Końcowy indeks trafia również na stdout. Zawiera wersję, status całej serii,
ewentualny błąd, manifest bazowego scenariusza oraz uporządkowane wpisy `runs`.
Każdy wpis podaje `id`, seed jako dokładny ciąg dziesiętny, status i ewentualny
błąd. Względna ścieżka `report` pojawia się dopiero po poprawnym zapisie raportu.
Stany przebiegu to `notStarted`, `running`, `finished`, `failed` i `cancelled`.

Błąd wykonania silnika, np. limit zdarzeń, zachowuje częściowy raport i pozwala
wykonać kolejne seedy; cała seria kończy się wtedy niezerowym kodem.
Anulowanie lub błąd I/O zatrzymuje dalsze uruchomienia, zachowując dotychczasowe
raporty i indeks. Pozostałe przebiegi mają stan `notStarted`.
Runner nie wylicza jeszcze zbiorczych statystyk ani przedziałów ufności.
Znaczenie seedów i przyszłe źródła losowości opisuje sekcja 1.4.
Rozbudowa tego runnera o macierze wariantów, zbiorcze porównania i obsługę
serii w Results jest zaplanowana w E8; powyżej opisano stan wdrożonej podstawy.

Sprawdzenie: testy E2E potwierdzają kolejność i powtórzenia seedów, dokładny
zakres int64, niezależność wyników od wcześniejszych przebiegów, zgodność
z pojedynczym replayem, zachowanie pliku źródłowego, kontynuację po limicie
zdarzeń oraz walidację przed utworzeniem katalogu. Osobno sprawdzono anulowanie
przed pierwszym przebiegiem. Przechodzą `go test ./...`, `go vet ./...` i build;
seria presetu referencyjnego dla seedów 1, 2, 1 ukończyła po 16 transferów
w każdym świeżym świecie.

### Commit 6: bajtowe Seq/Ack — 2026-10-28

Opis stanu po commicie 6; późniejszą rozbudowę odbiornika opisuje commit 7 niżej.

`Packet.PlaceInStream` zastąpiono osobnymi `Seq` i `Ack`. `Size` nadal oznacza
payload, a rozmiar transmisji obejmuje dotychczasowe 40 B nagłówków IPv4/TCP.
Klient i backend utrzymują oddzielne pozycje wysyłania i odbioru. Dane zajmują
tyle pozycji, ile mają bajtów; SYN i FIN po jednej, a sam ACK żadnej.

Profil `tcp-byte-stop-and-wait-v1` korzysta z logicznych pozycji `uint64`
i początkowych numerów zero. To jawne uproszczenie: nie odtwarzamy zawijania
32-bitowej przestrzeni numerów rzeczywistego TCP. Usunięto stary limit liczby
segmentów `uint32`; walidacja nadal chroni zakres `int`, dodawanie rozmiaru
nagłówków oraz mnożenie liczby segmentów przez ich rozmiar. Duży strumień
pozostaje licznikiem/metadanymi, bez alokowania całego payloadu.

Handshake sprawdza potwierdzenie SYN, a utrata końcowego ACK może zostać
obsłużona przez poprawne potwierdzenie niesione w danych. Powtórzony SYN
zachowuje istniejącą rezerwację. Retransmisja danych powtarza ten sam zakres;
duplikaty danych i ACK nie zwiększają liczników unikalnych bajtów. ACK spoza
wysłanego zakresu nie kończy transferu. Obecne FIN używa właściwych pozycji
bajtowych, przy zachowaniu uproszczonego zamykania.

Pozostaje jeden niepotwierdzony segment. Następny jest wysyłany dopiero po
potwierdzeniu całego bieżącego zakresu; ogólna ewidencja częściowych ACK należy
do późniejszego okna nadawczego. Nie wdrożono bufora danych poza kolejnością,
rwnd/cwnd, adaptacyjnego RTO, Reno, pełnej maszyny zamykania ani niezależnego
lifecycle. Ich aktualną kolejność określają commity 7–16 na liście wyżej. Stare raporty
`tcp-stop-and-wait-v1` i pomiar referencyjny opisują wcześniejszy profil.

Sprawdzenie: przechodzą `go test ./...`, `go vet ./...` i build. Testy obejmują
bajtowe pozycje handshake/danych/FIN, niepełny segment, duplikaty i retransmisje,
błędne ACK, przepełnienie pozycji oraz zakresy powyżej 32 bitów. Wszystkie osiem
scenariuszy referencyjnych ukończyło po 16 transferów z identycznymi licznikami
odebranego i potwierdzonego payloadu. Zmian nie zatwierdzano commitem Git.

### Commit 7: bufor odbiorczy i reklamowane okno — 2026-10-29

Opis stanu po commicie 7; okno nadawcze z commita 8 rozwija ten profil niżej.

Profil `tcp-receive-window-stop-and-wait-v1` nadal ma jeden niepotwierdzony
segment na klienta. Backend przechowuje osobny bufor zakresów bajtów każdego
połączenia, scala fragmenty, deduplikuje dane i potwierdza ciągły prefiks.
Uzupełnienie luki przesuwa ACK również przez wcześniej odebrane zakresy.
Przyjęte unikalne dane poza kolejnością zwiększają metrykę odebranych bajtów;
potwierdzone bajty klienta rosną dopiero po odpowiednim ACK.

`Packet.ReceiveWindowBytes` przenosi okno przez handshake i ACK. Klient
ogranicza rozmiar segmentu, obsługuje częściowe ACK dla jednego zakresu
i retransmituje tylko niepotwierdzony fragment. Duplikaty i stare ACK
nie cofają postępu. Ponowiony handshake nie zeruje nauczonego okna.

Konfiguracja `tcp.receiveBufferBytes` dotyczy każdego połączenia: domyślnie
65535 B, dopuszczalne 1–65535 bez skalowania okna. Pominięcie ustawienia
zachowuje zgodność ze starszym JSON; jawne zero jest błędem. Parametr jest
w formularzu TCP, CLI (`-tcp-receive-buffer`), normalizacji i raporcie.
`result.TCP.ReceiveBufferBytes` podaje faktyczny limit także dla domyślnego wejścia.

Odebrane dane w kolejności zwalniamy natychmiast. Zajętość bufora poza
kolejnością nie jest odejmowana wprost od reklamowanego zakresu; przyjęcie
późniejszych danych zachowuje miejsce na brakujący początek. Przy normalnych
pozycjach strumienia okno pozostaje równe pojemności. Zera nie interpretujemy
jako braku limitu: klient zatrzymuje nowe dane i może wznowić po aktualizacji.
Profil nie modeluje zatrzymanego odbiorcy ani persist probes; wymagają
oddzielnego rozszerzenia przed badaniem trwałego zerowego okna. Rozmiar
payloadu nadal jest metadanymi, a arytmetyka granic nie zawija `uint64`.

Obsługę danych i ACK wydzielono wtedy do `client/data.go` oraz `client/receive.go`;
refaktor po 17 przenosi transport do `protocols/tcp`. Po podziale z 2026-11-10
nadawca ma `protocols/tcp/sender/data.go` i `receive.go`, a odbiorca
`protocols/tcp/receiver/connection.go` i `buffer.go`.
Testy obejmują luki, nakładanie i duplikaty, ograniczenie okna, osobne bufory,
częściowe ACK i retry fragmentu, małe okno oraz utratę ACK w pełnej topologii.
Wiele segmentów w locie pozostaje zakresem commita 8.

### Commit 8: okno nadawcze — 2026-10-30

Opis stanu po commicie 8; adaptacyjne timery rozwija commit 9 poniżej.

Profil `tcp-sliding-window-v1` pozwala wysłać wiele segmentów przed powrotem
ACK. Nadawca przechowuje ich metadane w uporządkowanej kolejce, a limit danych
w locie wynika wyłącznie z reklamowanego `rwnd`. Nie dodajemy jeszcze `cwnd`
ani nowego parametru konfiguracji. `tcp.receiveBufferBytes` nadal określa
okno każdego połączenia: domyślnie 65535 B, zakres 1–65535 bez skalowania.

Klient oddziela bajty jeszcze niewysłane od wszystkich bajtów oczekujących
na potwierdzenie. Jeden kumulacyjny ACK usuwa całe potwierdzone segmenty
i przycina ewentualny niepotwierdzony koniec pierwszego pozostałego segmentu.
Przykładowo ACK=2049 zwalnia zakresy [1,1025) i [1025,2049), a dane od 2049
nadal czekają. Postęp i callback potwierdzenia liczą tylko nowy przyrost bajtów.

Przerwa między nowymi segmentami jest liczona od poprzedniego wysłania,
z początkową przerwą od gotowości połączenia i strumienia. ACK nie przesuwa tego terminu;
jeśli termin minął podczas oczekiwania na okno, nadawanie można wznowić od razu.
Retransmisje omijają tę przerwę. Każdy nowy segment jest osobnym zdarzeniem
silnika, także przy zerowej przerwie.

Jeden stały timer 1 s pilnuje najstarszego niepotwierdzonego fragmentu.
Dopisanie kolejnych segmentów, duplikat ACK i sama aktualizacja okna
nie przesuwają timeoutu. Nowy postęp ACK restartuje timer, gdy kolejka nadal
zawiera dane; pusta kolejka anuluje timer. Timeout ponawia tylko jej początek.
Automatyczne ukończenie transferu wymaga potwierdzenia całego payloadu;
ręczne `Close()` zachowuje dotychczasową semantykę wcześniejszego zamknięcia.

„W locie” oznacza wysłane dane bez kumulacyjnego potwierdzenia z perspektywy
klienta. Mogą już czekać na backendzie, a ich ACK wracać lub być utracony.
Backendowy bufor z commita 7 zachowuje swoje zasady. Nadal nie ma kontroli
przeciążenia, adaptacyjnego RTO, backoffu, fast retransmit ani persist probes.
RTO i Reno pozostają kolejnymi zakresami zgodnie z aktualnym planem.

Walidacja: pełny zestaw testów Go, `go vet` i build Go przeszły poprawnie.
Frontend: 102 testy, lint, TypeScript i build Vite również przeszły.
Końcowy niezależny review nie wykazał błędów poprawności. Po jego sugestii
dodano test strumienia zleconego po handshake: gotowość przy 400 ms i przerwa
100 ms dają pierwsze dane przy 500 ms, bez przesunięcia przez duplikaty ACK/SYN-ACK.
Testy klienta i pełnej topologii po tej zmianie przechodzą; reviewer potwierdził
domknięcie uwagi.

### Commit 9: RTT, adaptacyjne RTO i backoff — 2026-10-30

Opis stanu po commicie 9; kontrolę przeciążenia dodaje commit 10 poniżej.

Profil `tcp-adaptive-rto-v1` zachowuje okno nadawcze i jeden timer najstarszego
niepotwierdzonego fragmentu. Domyślne RTO startuje od 1 s, minimum to 200 ms,
maksimum 60 s. Pierwszy bezpieczny pomiar daje SRTT=RTT i RTTVAR=RTT/2;
kolejne używają wag 1/8 i 1/4, przy wariancji liczonej ze starego SRTT.
RTO = clamp(SRTT + max(1 ns, 4*RTTVAR), minimum, maximum).
Minimum 200 ms jest uzgodnionym ustawieniem eksperymentalnym; RFC 6298 zaleca
minimum 1 s. Początkowe RTO pozostaje 1 s, a dopiero pomiary mogą je obniżyć.

Jedna sonda per połączenie mierzy czas wirtualny od przekazania oryginalnego
segmentu do sendera klienta do ACK całego zakresu; obejmuje oczekiwanie
w lokalnych i sieciowych kolejkach. Czysty SYN/SYN-ACK może dostarczyć próbkę.
Karn wyklucza pomiar po retransmisji: pomijamy wszystkie ACK do końca zakresu
wysłanego przed ostatnim retry, łącznie z ACK dochodzącym do tej granicy
lub ją przekraczającym. Nowa sonda wymaga nowego wysłania po recovery.
To zachowawcza polityka, nie próba odgadywania czasu dostarczenia retry.

**Notatka do pracy: reguła Karna, czyli dlaczego pomijamy taki pomiar RTT.**
Po retransmisji nie wiadomo, czy otrzymany ACK potwierdza pierwsze wysłanie
segmentu, czy jego ponowienie. Dlatego nie używamy takiego niejednoznacznego
potwierdzenia do pomiaru RTT i aktualizacji estymatora RTO.

Przykład: segment wysłano w **0 ms**, ponowiono w **200 ms**, a ACK dotarł
w **250 ms**. RTT mogło wynosić **250 ms albo 50 ms**; sam ACK nie pozwala
tego rozstrzygnąć. Pomijamy tę próbkę, żeby nie zafałszować oszacowania.
W naszym symulatorze są to czasy wirtualne.

RFC dopuszcza wyjątek dla opcji TCP timestamps, która pozwala rozróżnić próby
wysłania; obecny profil jej nie implementuje. Powyższa polityka pomijania ACK
całego zakresu recovery jest naszym zachowawczym sposobem stosowania reguły.
Źródło do cytowania: [RFC 6298, §3 — Taking RTT Samples](https://www.rfc-editor.org/rfc/rfc6298.html#section-3).

Timeout ponawia wyłącznie najstarszy fragment i opcjonalnie podwaja RTO
do maksimum. Nowy postęp ACK restartuje timer i zeruje licznik prób fragmentu,
ale nie usuwa backoffu. Dopiero bezpieczna nowa próbka przelicza bazowe RTO
i zwija backoff. Duplikaty ACK, aktualizacje okna i wysłanie końca kolejki
nie przesuwają timera. Po retransmisji SYN adaptacyjny transfer startuje
z max(3 s, bieżące RTO), ograniczonym maksimum konfiguracji.

Konfiguracja `tcp.rto` wybiera `adaptive` lub `fixed`, niezależny
`exponentialBackoff` i dodatnie, uporządkowane timeouty initial/minimum/maximum.
Tryb fixed nadal zbiera bezpieczne pomiary RTT, ale zachowuje stałą bazę RTO;
fixed bez backoffu odtwarza wcześniejszą politykę. Formularz, JSON scenariusza,
legacy API i CLI przekazują te same efektywne ustawienia.

Osobno konfigurujemy dotychczasowy idle timeout klienta (20 s), półotwartego
stanu LB (5 s) i ustanowionego stanu LB (50 s). Brak pola zachowuje default,
zero wyłącza dany limit. Cleanup LB nadal działa co 5 s. Dla badań długiego
backoffu trzeba wyłączyć lub wydłużyć konkurujące idle timeouty i zachować
jednakową politykę między porównywanymi wariantami. Nie jest to jeszcze
niezależny lifecycle z commita 16 ani nowy timer serwerowego SYN-ACK/FIN.

Raport zapisuje efektywną konfigurację oraz RTT/SRTT/RTTVAR, bazowe i bieżące
RTO i liczbę bezpiecznych próbek każdego utworzonego klienta, także po jego
zamknięciu lub usunięciu. `Samples=0` odróżnia brak pomiaru od RTT równego zero.
Formuły i backoff oparto na [RFC 6298](https://www.rfc-editor.org/rfc/rfc6298.html).
Nadal nie ma cwnd ani fast retransmit; następny zakres to podstawowy Reno.

Walidacja: pełne testy Go, `go vet` i build Go przeszły. Frontend: 105 testów,
lint, TypeScript i build Vite przeszły. Testy obejmują znane wartości estymatora,
Karna, backoff i jego limit, retransmisje SYN, synchroniczne ACK przy t=0,
przepełnienie czasu, sprzątanie oraz niezależne idle timeouty w pełnej topologii.
Niezależny review nie pozostawił błędów poprawności; poprawiono nieaktualny opis
w README i zachowano RTT wyłącznie w osobnej części raportu, bez powielania go
w starych DTO trasowanych klientów. Zmian nie zatwierdzano commitem Git.

### Commit 10: podstawy Reno — 2026-10-31

Profil `tcp-reno-foundation-v1` dodaje osobny stan kontroli przeciążenia
każdego klienta. Domyślnie `reno`, początkowe okno 4×1024 B oraz próg
slow start 65535 B. `none` odtwarza wcześniejszy baseline ograniczony przez rwnd.
Nowe dane wymagają kredytu w obu oknach; już wysłanych bajtów nie odejmujemy
dwukrotnie od reklamowanego końca rwnd. Retransmisja nie zwiększa unikalnego
FlightSize, a po redukcji okna wcześniej wysłane dane nadal pozostają w locie.

Slow start zwiększa cwnd o min(nowe potwierdzone bajty, MSS) na ACK.
Przy cwnd >= ssthresh przechodzimy do congestion avoidance: licznik nowych
potwierdzonych bajtów daje jeden MSS wzrostu po potwierdzeniu okna, najwyżej
raz na ACK. ACK przekraczający próg należy wyłącznie do poprzedniej fazy,
bez ponownego liczenia jego bajtów. Duplikaty i same aktualizacje rwnd
nie powiększają cwnd; ACK handshake też nie. Po retransmisji SYN data startuje
z jednym MSS. Wybrany profil oparto na RFC 5681, sekcja 3.1.

Pierwszy RTO danego oryginalnego segmentu ustawia
ssthresh=max(FlightSize/2, 2×MSS), a każdy RTO redukuje cwnd do jednego MSS.
Znacznik końca oryginalnego segmentu przeżywa częściowy ACK: przycięty koniec
tego samego segmentu nie powoduje następnego zmniejszenia progu. To osobny
stan od dotychczasowego limitu prób resetowanego przy postępie ACK.
Nowe dane czekają na miejsce w zmniejszonym oknie; retransmisja początku
pozostaje dozwolona. Adaptacyjne RTO, Karn i backoff zachowują swoje reguły.

Przed rzeczywistym wysłaniem nowych danych po przerwie dłuższej niż bieżące
RTO restartujemy cwnd do min(okno początkowe, bieżące cwnd) i zerujemy licznik
CA. Okno początkowe uwzględnia redukcję do jednego MSS po retransmisji SYN.
Ostatnie wysłanie uwzględnia retransmisje. Ten restart z RFC 5681, sekcja 4.1,
nie jest timeoutem sprzątania stanu klienta/LB. Pełna walidacja okna przy
ograniczeniu przez przerwy nadawcy lub rwnd pozostaje późniejszym rozszerzeniem.

Kontrakt `tcp.congestionControl` zawiera mode, initialWindowSegments oraz
initialSlowStartThresholdBytes. Frontend ma osobną sekcję TCP, CLI odpowiednie
flagi, a raport zapisuje ustawienia i ostatni stan każdego utworzonego klienta
w ClientCongestion, również po cleanup. Topologia pokazuje dane w locie;
cwnd i ssthresh wyłącznie w trybie Reno. Parametry użytkownika mogą tworzyć
profile eksperymentalne: początkowe okno >4 MSS wykracza poza wybrane zalecenie
RFC 5681. Konfigurację i arytmetykę ograniczamy do bezpiecznego zakresu int64.

Nie dodajemy fast retransmit/recovery (commit 11), nowych algorytmów CC
ani ogólnego interfejsu strategii z commita 12. To podstawa Reno, nie pełny
odpowiednik Linux TCP. [RFC 5681](https://www.rfc-editor.org/rfc/rfc5681.html).

Walidacja: pełne testy Go, vet i build przeszły. Frontend: 108 testów, ESLint,
TypeScript i build Vite przeszły. Testy obejmują oba okna, częściowe i kumulacyjne
ACK, próg SS→CA, redukcję po RTO i zachowanie znacznika po częściowym ACK,
SYN retry, restart po bezczynności, cleanup i tryb none. Pełna topologia
potwierdza ograniczenie burstu i odzyskanie brakującego początku bez duplikacji
payloadu. Raport i topologia zachowują zgodne metryki. Niezależny review wykrył
restart używający pierwotnego 4-MSS okna po retransmisji SYN; poprawiono go
na efektywne 1 MSS i dodano test regresji. Końcowy review nie pozostawił uwag.
Smoke CLI dla reno i none zakończył po dwa transfery 65536 B, zachowując stan
klientów w raporcie i zero danych w locie po zamknięciu. Bez commitowania w Git.

### Wdrożony commit 11: fast retransmit i klasyczne Reno recovery

Profil `tcp-reno-fast-recovery-v1` dodaje wczesne wykrywanie straty po trzech
kwalifikujących duplikatach ACK. Potwierdzenie musi dotyczyć bieżącego początku
niepotwierdzonych danych, nie przenosić payloadu ani SYN/FIN i zachować poprzednie
surowe rwnd. Zwykła aktualizacja okna nie zwiększa licznika duplikatów.

Fast retransmit ponawia najstarszy fragment bez zmiany SEQ, danych w locie ani
pozostałego nowego payloadu. Korzysta ze wspólnego limitu retry i licznika
dataRetransmissions. Restartuje bieżący RTO bez backoffu, unieważniając sondę
RTT zgodnie z regułą Karna przed wywołaniem sendera.

Recovery ustawia ssthresh=max(FlightSize/2, 2×MSS) i cwnd=ssthresh+3×MSS.
Następne duplikaty zwiększają cwnd o MSS, z limitem opartym na liczbie
pierwotnie oczekujących segmentów. Nowe dane nadal respektują rwnd i przerwę
nadawcy. Pierwszy ACK robiący postęp, także częściowy, kończy recovery przy
cwnd=ssthresh i nie powoduje dodatkowego wzrostu na tym samym ACK.
Osobny znacznik końca starego flightu blokuje ponowne wejście przez opóźnione
duplikaty; po potwierdzeniu tej granicy kolejna strata może uruchomić nowe
recovery. Timeout opuszcza recovery i zachowuje redukcję do jednego MSS.

`tcp.congestionControl.fastRetransmit` steruje fast retransmit i recovery razem.
Domyślnie jest true dla Reno i false dla none; jawne true wymaga Reno.
CLI: `-tcp-fast-retransmit=false` odtwarza timeout-only recovery. Starszy JSON
oraz komunikat WS wybierający none bez nowej flagi dalej działają; jawne
sprzeczne żądanie zgłasza angielski błąd walidacji.

Raport udostępnia bieżący DuplicateACKs i sumaryczny FastRetransmissions per
klient. Szybkie retry są podzbiorem dataRetransmissions,
więc nie sumujemy tych liczników. Topologia udostępnia oba liczniki i dynamiczne
tcpPhase, a inspector pokazuje czytelną fazę kontroli przeciążenia.
Close/Shutdown czyści aktywne recovery i liczbę bieżących duplikatów,
zachowując sumaryczną liczbę szybkich retransmisji.

To klasyczne Reno według wybranego zakresu RFC 5681 §2 i §3.2. Limited Transmit
na pierwszych dwóch duplikatach oraz NewReno pozostają poza profilem;
kilka luk w jednym flight może nadal wymagać RTO. Zasoby hosta i późniejsze
SACK/ECN nie zostały dołączone do tego zakresu.

Walidacja: pełne testy Go, `go vet` i build; frontend 111 testów, ESLint,
TypeScript i build. Testy obejmują stan przed synchroniczną odpowiedzią,
duplikaty i aktualizacje rwnd, ograniczenie inflacji, częściowe ACK, ponowną
stratę w nowym flight, RTO podczas recovery, Karna, wspólny limit prób oraz
czyszczenie. Pełna topologia odzyskuje pojedynczą stratę przed RTO, a po
wyłączeniu flagi zachowuje wcześniejszą ścieżkę timeoutu. Niezależny review
wykrył problem domyślnej flagi w starszym WS; poprawiono go i dodano regresję.
Pomiary po zmianie zapisano w [perf-results.md](../perf-results.md): po pięć
przebiegów dwóch konfiguracji CLI i pięć przebiegów HTTP/WS. Bazowy CLI ma
medianę 749 544 pakietów/s, HTTP/WS 702 784; scenariusz ze stratami potwierdza
5,13× więcej danych w tym samym czasie wirtualnym niż poprzedni profil.
Nie utworzono commita Git.

### Wdrożony commit 12: wymienne CC i Tahoe — 2026-11-01

Profil raportu `tcp-congestion-strategies-v1` wybiera `reno`, `tahoe` albo
`none` przed handshake. Domyślnie pozostaje Reno. Wspólna część TCP odpowiada
za SEQ/ACK, rwnd, bufor nadawczy, RTT/RTO, Karna, walidację duplikatów ACK,
limit prób i wykonanie retransmisji. Strategia nie zna klienta, silnika ani
przepustowości zdalnego łącza; otrzymuje fakty o potwierdzeniach, stratach,
wysyłaniu i bezczynności, a udostępnia okno, próg i fazę.

`congestion.go` spina klienta ze strategią; `congestion_policy.go` definiuje
jej wewnętrzny interfejs. Wspólne reguły slow start i congestion avoidance
są w `congestion_window.go`, reguły Reno i Tahoe w osobnych plikach,
a wspólne wykrywanie straty w `congestion_loss.go`. Licznik retransmisji
i granica chronionego flightu są niezależne od aktywnego Reno recovery.
Osobny znacznik pierwszego RTO danego segmentu nie jest ustawiany przez
fast retransmit; pierwszy rzeczywisty timeout nadal używa bieżących danych
w locie do obliczenia progu.

Po trzecim duplikacie ACK Tahoe ponawia najstarszy segment, ustawia
ssthresh=max(FlightSize/2, 2×MSS), cwnd=1×MSS i wraca do slow start.
Kolejne duplikaty nie zwiększają okna. Pierwszy ACK potwierdzający nowe dane
normalnie rozwija slow start, np. z 1 do 2 MSS. Reno zachowuje dotychczasowe
recovery i deflację do progu na pierwszym ACK robiącym postęp. To profil
reakcji Tahoe na stratę przy wspólnych założeniach symulatora, nie kopia
wszystkich historycznych szczegółów stosu TCP.

Konfiguracja natywna, CLI, starszy WS, formularz, topologia i raport obsługują
Tahoe. `fastRetransmit` oznacza wczesną retransmisję, a wybrany algorytm
określa reakcję okna. Domyślnie true dla Reno/Tahoe i false dla none;
jawne false pozostaje zachowane. Starszy WS przy zmianie algorytmu bez
tej flagi przyjmuje domyślną wartość nowego trybu, a bez zmiany trybu
zachowuje dotychczasowe ustawienie.

Strategia może określić najwcześniejszy wirtualny termin wysłania nowych
danych. Nadawca łączy go z przerwą workloadu i ponownie sprawdza przed emisją;
uwzględnia przesunięcie terminu w obie strony. Reno, Tahoe i none nie dodają
pacingu. Retransmisje pozostają bezpośrednią ścieżką wspólnego TCP.
Pełne próbkowanie delivery rate i pacing retransmisji wymagane przez wybrany
BBR należą do commita 35; sam interfejs ich jeszcze nie implementuje.

Testy porównują reakcję Reno i Tahoe na tę samą stratę w pełnej topologii,
unikalny payload, okna i timery, również po wyłączeniu fast retransmit.
Pokrywają publiczne ustawienia, raportowanie i terminy pacingu przez
testową strategię. Pełne testy Go, `go vet` i build backendu przeszły;
frontend ma 112 przechodzących testów, lint, TypeScript i build Vite.
Niezależny review bez otwartych uwag. Cztery krótkie przebiegi CLI Reno/none,
każdy bez strat i ze stratami, dały identyczne wyniki modelu względem binarki
commita 11 po pominięciu czasu wykonania. Liczby zdarzeń to odpowiednio
27 372, 12 205, 27 372 i 14 541. To kontrola regresji zachowania,
nie pomiar wydajności. Benchmarki pozostają późniejszym etapem.
Nie utworzono commita Git.

### Wdrożony commit 13: profil CUBIC z RFC 9438 — 2026-11-01

Dodano `cubic` za wspólnym interfejsem kontroli przeciążenia. Reno pozostaje
domyślne; Reno, Tahoe i none zachowują dotychczasową semantykę. Profil CUBIC
ma stałe C=0,4 i beta=0,7, wzrost według funkcji sześciennej w epokach,
region Reno-friendly z aktualizacją W_est i alpha, oraz fast convergence
sterowane przez `tcp.congestionControl.cubicFastConvergence`.
Flaga domyślnie ma true; przy pojedynczym odizolowanym przepływie można
ją wyłączyć. W innych trybach jest zachowana, ale nie zmienia zachowania.

Profil wyraźnie wybiera istniejący slow start w stylu Reno zamiast HyStart++
oraz dotychczasowe klasyczne fast recovery. Różnica w reakcji na stratę
to ssthresh=max(floor(0,7×FlightSize), 2×MSS); przy 8192 bajtach w locie
próg to 5734 bajty, a okno recovery 8806. Timeout zmniejsza cwnd do jednego
MSS. Powtórne RTO tego samego oryginalnego segmentu nie zmniejsza ponownie
progu. Pierwsza epoka congestion avoidance po RTO zaczyna z K=0 i
W_max=W_est=cwnd_epoch. Nowa niezależna strata ma własny punkt odniesienia.

Wzrost ułamkowy nie ginie przy zaokrąglaniu do bajtów. Obliczenia używają
segmentów i sekund zgodnie z RFC, a wysyłane i raportowane limity są w bajtach.
W_est uwzględnia liczbę nowo potwierdzonych segmentów; wzrost w obszarze
wklęsłym/wypukłym jest naliczany na nowy ACK. Cel z funkcji dla t+SRTT
jest ograniczony do [cwnd, 1,5×cwnd]. Używamy SRTT mierzonego przez nadawcę,
również przy stałym RTO; algorytm nie zna przepustowości zdalnych łączy.

Wspólna część TCP przekazuje strategii pomiar ACK oraz lokalną informację
o backlogu, przerwie workloadu, rwnd i danych w locie. CUBIC wyklucza z czasu
epoki ograniczenia nadawcy/odbiorcy, w tym przerwy krótsze niż RTO. Zwykłe
czekanie na ACK z pełnym cwnd nadal jest czasem aktywnym. Odczyt stanu nie
przesuwa zegara, a same upływające sekundy nie zwiększają okna bez ACK.

Konfiguracja natywna, starszy WS, CLI, formularz, obserwacje, topologia
i raporty przenoszą tryb CUBIC i jawne false dla fast convergence.
CLI: `-tcp-congestion-control cubic -tcp-cubic-fast-convergence=false`.
Model raportu pozostaje `tcp-congestion-strategies-v1`; efektywne ustawienia
algorytmu są zapisane w TCP.CongestionControl oraz w scenariuszu manifestu.

To ograniczony profil na podstawie RFC 9438, nie pełny stos Linux CUBIC.
HyStart++, SACK/NewReno, ECN, undo fałszywie wykrytej straty i pełne
window validation z RFC 7661 nie są dodawane tym zakresem. Odbiorca nadal
ma niewyskalowane rwnd; większe okna wymagają osobnego rozszerzenia transportu.
Źródło: https://www.rfc-editor.org/rfc/rfc9438.html

Walidacja: pełne `go test ./...`, `go vet ./...` i build backendu przechodzą;
frontend ma 113 przechodzących testów, lint, TypeScript i build Vite.
Testy obejmują epokę w czasie zero, oba obszary krzywej, target clamp,
region Reno-friendly i zmianę alpha, fast convergence on/off, RTO i nową
stratę po RTO, wzrost ułamkowy, bezpieczny limit bajtów i wyłączenie pauz
z zegara. Przebieg pełnej topologii potwierdza payload z CUBIC, także przy
wyłączonym fast retransmit. Sześć krótkich przebiegów CLI Reno/Tahoe/none
bez strat i ze stratami porównano z binarką zakresu 12: wyniki modelu są
identyczne po pominięciu WallTime i nowego, nieaktywnego dla tych algorytmów
pola CubicFastConvergence. Liczby zdarzeń: Reno 27 372/12 205,
Tahoe 27 372/11 688, none 27 372/14 541. To kontrola regresji,
nie pomiar wydajności. Niezależny review po implementacji nie wskazał
defektów wymagających poprawy. Nie utworzono commita Git.

Pomiary po zakresie 13 zapisano w [perf-results.md](../perf-results.md),
seria 2026-11-01. Użyto zamrożonych scenariuszy baseline i lossy-access
z poprzedniej serii dla Reno/Tahoe/CUBIC/none: 40 pomiarów CLI i 20 HTTP/WS,
plus 12 rozgrzewek. Środowisko natywne Windows zachowano dla porównywalności.
Zapisano rewizję bazową 49f314fedc0cf2900ec23c2c06c54e8ec3484c4e,
niezacommitowane zmiany CUBIC, hashe źródeł/binarki, efektywne TCP i wyniki
w archiwum `.repo-backups/benchmarks-history-2026-12-03/results/2026-11-01-cc13-algorithms.json`.

### Refaktor: osobny pakiet kontroli przeciążenia — 2026-11-01

Algorytmy Reno, Tahoe, CUBIC i none oraz ich stan, obliczenia i walidację
konfiguracji przeniesiono wtedy do `simulator/client/congestion-control/`.
Po refaktorze 17 ich aktualna lokalizacja to `simulator/protocols/tcp/congestion-control/`.
Pakiet Go nazywa się `congestioncontrol`; udostępnia fabrykę `New`, interfejs
`Policy` oraz struktury ACK, SenderState, Loss i State zawierające lokalne
fakty TCP i wynik algorytmu. Konkretne strategie, zegar i matematyka pozostają
prywatne. Pakiet importuje wyłącznie bibliotekę standardową i wspólny `model`.

Klient zachowuje `congestion-adapter.go` do przekazywania zdarzeń i raportowania
stanu oraz `loss-detection.go` do wspólnego śledzenia duplikatów ACK i prób.
SEQ/ACK, rwnd, bufory, timery, retry i planowanie zdarzeń pozostają mechaniką TCP.
Algorytmy nie mają dostępu do klienta, silnika ani modelowanych łączy.
Test architektury pilnuje tego kierunku zależności. Prywatne testy matematyki
i zegara CUBIC przeniesiono razem z implementacją; publiczne testy klienta
pozostają w `client/tests/behavior/unit/`.

To zmiana struktury, bez nowego algorytmu, ustawień ani numeru commita.
Wcześniejszy pomiar po zakresie 13 opisuje źródła przed tym wydzieleniem;
jego zapisane wyniki i hashe pozostają historycznym punktem odniesienia.
Walidacja: pełne testy Go, `go vet` i build przeszły, zachowano wszystkie
295 funkcji testowych. Osiem krótkich przebiegów Reno/Tahoe/CUBIC/none,
bez strat i ze stratami, daje identyczne wyniki modelu względem wcześniejszej
binarki po pominięciu czasu wykonania. Niezależny review potwierdził brak
zmian w logice algorytmów i kolejności zdarzeń. Nie utworzono commita Git.

### Wdrożony commit 14: NewReno — 2026-11-02

Osobny tryb `newReno` w `protocols/tcp/congestion_control` korzysta ze wspólnego
slow start i congestion avoidance. Profil oparto na RFC 6582, sekcje 3.2 i 4,
bez opcjonalnych heurystyk ACK/timestamp, Limited Transmit ani SACK.
Domyślnym algorytmem nadal jest Reno; NewReno wybieramy w natywnym scenariuszu,
CLI, starszym kontrakcie frontendu lub formularzu. Raport zapisuje wybrany tryb.

Przy wejściu w fast recovery zapisujemy wyłączną granicę starego zakresu danych.
Częściowy ACK powoduje ponowienie najstarszego niepotwierdzonego fragmentu,
częściowe zmniejszenie cwnd i pozostawanie w recovery. Nowe dane nie przesuwają
tej granicy. Pierwszy częściowy ACK odnawia RTO, następne zachowują termin.
Pełny ACK kończy recovery z pierwszym wariantem deflacji RFC:
`cwnd=min(ssthresh, max(bajty nadal w locie, MSS)+MSS)`.
Timeout kończy recovery i uruchamia dotychczasową reakcję z cwnd równym MSS.

Jawna granica profilu: bazowy guard RFC dopuszcza nowy fast retransmit dopiero,
gdy ACK potwierdzi dane poza poprzednią granicą, również po RTO.
Początkowa granica wynika z SYN na pozycji zero; utrata pierwszego bajtu payloadu
przed jakimkolwiek postępem danych czeka więc na RTO. To celowy wybór profilu,
nie wynik kolejki ani schedulera Go. Uwzględniać go w porównaniach z referencją.

`Policy.OnACK` zwraca decyzję o ponowieniu fragmentu i zachowaniu timera;
`OnLoss` może odrzucić spóźniony sygnał straty. Klient zachowuje bufory, timery,
limity prób, regułę Karna i księgowanie payloadu. Stan jest gotowy przed emisją,
która może synchronicznie wywołać następny ACK. Review znalazł też przypadek
ACK dostarczonego przez callback obserwatora payloadu; poprawiono odrzucanie
decyzji o retry, jeśli nowszy ACK zdążył już potwierdzić tę lukę.

Testy obejmują liczbowe okna, granicę recovery, kilka strat, częściowy fragment,
termin RTO, ochronę po timeoutach, wyłączenie fast retransmit, callbacki
synchroniczne i pełny przebieg przez modelowane łącza oraz LB.
Przeszły pełne testy Go, `go vet`, build, 114 testów frontendu, lint,
TypeScript i build Vite. Niezależny review potwierdził poprawkę callbacku;
osiem porównań przed/po zachowało wyniki dotychczasowych algorytmów.
Zbudowano oba obrazy Dockera i sprawdzono krótki przebieg NewReno w kontenerze.

Pomiary z `perf-results.md`: zamrożone baseline i lossy-access, po pięć
pomiarów CLI plus rozgrzewka dla Reno/NewReno oraz takie same powtórzenia
HTTP/WS dla baseline. Mediany NewReno to 812 571 i 433 915 pakietów/s w CLI
oraz 807 468 pakietów/s przez HTTP/WS. W stratnym scenariuszu RTO retry spadły
z 3133 do 539, a potwierdzony payload wzrósł o około 2,3%; dane dotyczą jednego
seedu i wybranego profilu, nie ogólnej przewagi algorytmu. Pomiary wykonano
natywnie na Windows/Go 1.23.2, zgodnie z wcześniejszą metodą; obrazy Docker
sprawdzono osobno. Archiwum: `.repo-backups/benchmarks-history-2026-12-03/results/2026-11-02-cc14-newreno.json`.
Nie utworzono commita Git.

Porządki po review jakości — 2026-11-02: wspólny `CongestionMode.Valid()`
zastąpił powielone walidatory Go, a frontend używa jednej listy opcji i typu
wyprowadzonego z tej listy. Testy polityki sprawdzają publiczny stan i reakcje
zamiast reprezentacji recovery; dwa pliki testów klienta scalono w jeden.
Helper `receiveThreeDuplicateACKs` opisuje dostarczane ACK, bez obietnicy retry;
komentarz licznika uwzględnia też częściowe ACK. Numeracja planu pozostaje ta sama.
Pomiary powyżej opisują wersję sprzed tych porządków; archiwum zachowuje
identyfikację faktycznie zmierzonych źródeł i binarki.

Źródło: https://www.rfc-editor.org/rfc/rfc6582.html

### Wdrożony commit 15: zamykanie TCP — 2026-11-02

Wprowadzono jawne stany zamykania klienta i backendu: FIN_WAIT_1/2,
CLOSE_WAIT, LAST_ACK, CLOSING oraz TIME_WAIT. `Close()` pozwala dokończyć
wcześniej zaakceptowany strumień, wraz z retransmisjami danych. W tym profilu
FIN wysyłamy dopiero po potwierdzeniu całego payloadu. Peer FIN kończy tylko
jego kierunek wysyłania; klient może nadal dokończyć własny strumień.

FIN zajmuje jedną pozycję SEQ, rezerwowaną raz; kolejne próby używają tego samego
numeru. Backend zachowuje stan aż do końcowego ACK. Aktywna strona zamykająca
pozostaje w TIME_WAIT przez 2×MSL i odpowiada na powtórzony FIN, odnawiając ten
czas. Zakończenie payloadu, stan TCP i wynik zamykania są osobnymi obserwacjami.
Utrata FIN lub końcowego ACK nie kasuje sukcesu już potwierdzonego transferu.

Konfiguracja `tcp.close`: `mslNanoseconds` (domyślnie 30 s),
`finWaitTimeoutNanoseconds` (60 s), `maxFINRetries` (5; zakres 0–30).
Zero retry oznacza pierwsze nadanie FIN bez ponowień. MSL musi być dodatnie,
a 2×MSL musi mieścić się w czasie silnika. Domyślny TIME_WAIT trwa 60 sekund
wirtualnych; krótkie eksperymenty mogą więc kończyć się z takim stanem klienta.
CLI: `-tcp-msl`, `-tcp-fin-wait-timeout`, `-tcp-fin-retries`.

Timery FIN są oddzielne od danych. Klient zaczyna od aktualnego RTO, backend
od skonfigurowanego początkowego RTO, ponieważ nie ma własnego estymatora RTT
payloadu. Backoff i jego maksimum wynikają z konfiguracji RTO; retransmisje FIN
nie zmieniają pomiarów RTO ani liczników retransmisji danych. FIN_WAIT_2 ma własny
limit oczekiwania. Reset RST jest sprawdzany względem stanu i pozycji sekwencyjnych.

LB utrzymuje trasę do zakończenia zamykania; zwykły idle timeout ustępuje timerom
zamykającego transportu. Poprawne zamknięcie klienta nie usuwa zdalnie stanu
backendu. Ciche zniknięcie/forced Shutdown nadal korzysta z poprzedniego wspólnego
sprzątania; pełna niezależność lifecycle i własnych timeoutów pozostaje commitem 16.

Raport zapisuje `effectiveClose` oraz `clientConnection`; frontend ma sekcję
konfiguracji zamykania, opisane tooltipy, stan TCP i wynik zamknięcia w topologii.
Model manifestu zmieniono na `tcp-closing-v1`, aby rozróżnić zmiany liczby pakietów
i zajętości połączeń od wcześniejszego profilu `tcp-congestion-strategies-v1`.
Historyczne wyniki wydajności zachowują swoją wersję i identyfikację źródeł.

Granice profilu: FIN bez payloadu/PSH, stała polityka automatycznej odpowiedzi
FIN po stronie backendu, brak challenge ACK i ponownego użycia TIME_WAIT.
To ograniczony profil RFC 9293, a nie pełna implementacja stosu Linux.
Testy obejmują utratę każdego pakietu zamykania przez sieć/LB, half-close,
zamknięcie równoczesne, niepoprawne FIN/RST, backoff, granice timerów,
powtórzony FIN, callbacki synchroniczne i oddzielne wyniki payloadu/zamykania.
Review poprawności, a następnie osobny review jakości wykonano przed review autora.
Nie utworzono commita Git.

Źródło: https://www.rfc-editor.org/rfc/rfc9293.html#section-3.6

### Wdrożony commit 16: niezależny lifecycle — 2026-11-02

Usunięto `RemoveServer()` i callback LB podpinany do `Client.OnClose`.
LB nie zatrzymuje klientów, nie wywołuje `Server.ForgetConnection()` i nie odczytuje
ich wewnętrznych stanów TCP do decyzji o cleanupie. `World.StopBackend()` zastępuje
sprzężone `RemoveBackend()`: zatrzymuje wyłącznie backend, pozostawiając jego
węzeł i łącza w grafie. Istniejące przepływy nie migrują na inny backend.

Po review uproszczono zapis LB do `lastActivity` i jednej z czterech faz:
half-open, established, closing, reset. Usunięto `SetCloseConfig()`, wyliczanie
retencji z RTO/MSL i całe śledzenie pozycji SEQ/ACK oraz potwierdzeń FIN w LB.
Endpointy nadal mają własne, niezmienione mechanizmy TCP.

Każda faza ma własny idle timeout w `resources.loadBalancer`:
`halfOpenIdleTimeoutNanoseconds` = 5 s, `establishedIdleTimeoutNanoseconds` = 50 s,
`closingIdleTimeoutNanoseconds` = 120 s, `resetIdleTimeoutNanoseconds` = 10 s.
Pominięcie zachowuje domyślną wartość, zero wyłącza daną fazę; konfiguracja
jest też w CLI, frontendzie i raporcie `LBIdleTimeouts`. Nie dopasowujemy tych
limitów automatycznie do RTO, MSL ani timerów FIN endpointów.

SYN klienta tworzy half-open; ACK klienta bez SYN/FIN/RST, również DATA+ACK,
promuje do established. FIN z dowolnej strony wybiera closing, a RST reset.
Reset ma pierwszeństwo; closing/reset nie są ponownie otwierane przez opóźnione
pakiety. Obsługiwany pakiet pasujący do mapowania z dowolnego kierunku odświeża
aktywność w chwili przetwarzania przez LB, przed jego chaosem/dropem na wyjściu.
Niepoprawne kształty pakietów nie zmieniają obserwacji; błędny SYN nie tworzy trasy.
Formalnie obsługiwany RST może zmienić fazę LB, mimo że endpoint odrzuci jego SEQ.

Sweep co 5 s wygasza wyłącznie mapowania LB. Pakiet po nominalnym idle limicie,
ale przed sweepem, może odświeżyć wpis; remisy wynikają z kolejności zdarzeń silnika.
Krótki jawny timeout closing może wygasić trasę przed retransmisją FIN i jest
to efekt polityki LB, bez zatrzymywania endpointów. Domyślna retencja po FIN
wynosi teraz 120 s. Rejestracje endpointów służą doręczaniu i historii, osobno
od aktywnych tras. Bez mapowania odrzucamy non-SYN; kolejny SYN może utworzyć
nowe przypisanie. To uproszczenie inspirowane IPVS, bez pełnej zgodności tabel
stanów, wykrywania nowej inkarnacji połączenia czy wymuszania cleanupu endpointu.

Backend ma własny, stały limit nieukończonego handshake (domyślnie 5 s)
i opcjonalny idle timeout zestawionego połączenia (domyślnie wyłączony).
Konfiguracja w `tcp`: `backendHalfOpenIdleTimeoutNanoseconds` oraz
`backendEstablishedIdleTimeoutNanoseconds`; jawne zero wyłącza dany limit.
CLI, frontend i raport zawierają te ustawienia. Ruch odświeża aktywność lokalnego
backendu; zamykanie nadal ma osobne timery. Nie doszedł timer retransmisji SYN-ACK.

Dostępność backendu dla nowych mapowań jest zapisem LB aktualizowanym przez
obecne uproszczone proby i ich timeouty, bez odczytywania `Killed` podczas forwardingu.
Algorytm wyboru widzi konfigurację backendu i liczbę mapowań znaną LB.
Pełne sieciowe health checks pozostają commitem 25. Pakiet wyemitowany przed
awarią nadal może dotrzeć. Odbiorca sam decyduje o przyjęciu pakietu.

`World.Stop()` pozostaje jawnym wyjątkiem: zatrzymuje wszystkie endpointy,
czyści kolejkę silnika i oczekujący ruch sieci. Reset interaktywny odrzuca świat
i publikuje pusty stan. Aktualny profil eksperymentów: `tcp-lb-mapping-timeouts-v1`;
historyczne pomiary zachowują swoje wersje, bez nowej kampanii wydajnościowej.

Pierwsze review zakresu 16 doprowadziło do czasowego dodania walidacji SEQ/RST
i retencji zależnej od RTO. Po dyskusji zastąpiono je niezależną polityką powyżej;
testy rozróżniają teraz nieobsługiwany kształt od RST odrzuconego przez odbiorcę,
a odzyskanie FIN zależy od jawnie skonfigurowanego limitu LB. Zachowano
uproszczenie pełnego czyszczenia map LB i jawny globalny wyjątek Stop/reset.
Po uproszczeniu polityki LB wykonano ponownie niezależny review poprawności,
a następnie osobny review jakości kodu; oba zakończyły się bez otwartych uwag.
Przeszły pełne testy Go, vet/build, 120 testów frontendu, lint, TypeScript,
build Vite oraz kontrolny przebieg CLI z czterema niezależnymi limitami LB.
Nie utworzono commita Git; kod jest przeznaczony do końcowego review autora.

## Etap 1: własny symulator TCP

Wymaganie inżynierki dotyczące własnego TCP oznacza **model protokołu**,
a nie stos obsługujący rzeczywiste pakiety z pominięciem stosu systemowego.

Symulator ma umożliwiać szybkie i powtarzalne badanie zachowania balancera
i kontrolera dla jasno określonych scenariuszy.

Poniżej rozdzielono ustalenia audytu istniejącego kodu od propozycji docelowego
modelu. Audyt 1.1 opisuje stan sprzed refaktoru. Wdrożony zakres migracji
opisano w sekcji 1.11; pozostałe modele są planem dalszej przebudowy.

### 1.1. Historyczny audyt kodu sprzed migracji — 2026-10-18

Historyczne uwagi o braku modelu aplikacji nie są zadaniami do realizacji;
ten zakres został wykluczony decyzją z 2026-10-25.

Audyt statyczny obejmuje `simulator/client`, `server`, `balancer`, `algorithms`,
`model`, `main.go` i obsługę wizualizacji. Nie jest to walidacja wydajności.
W aktualnym kodzie nie ma plików testowych `*_test.go`.

| Obszar            | Co istnieje                                                           | Braki i ograniczenia                                                                                                                                         |
| ----------------- | --------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Handshake TCP     | SYN → SYN-ACK → ACK w `client/client.go:54` i `server/server.go:198`. | Brak maszyny stanów po obu stronach i poprawnej obsługi duplikatów. Pierwsza retransmisja SYN nie jest uruchamiana.                                          |
| Dane TCP          | Wysyłanie PSH i oczekiwanie na ACK w `client/client.go:107`.          | Stop-and-wait: najwyżej jeden segment oczekuje na ACK. Brak okna transmisji, kontroli przeciążenia i poprawnej walidacji ACK.                                |
| Sekwencje         | `Packet.PlaceInStream` w `model/packet.go:15`.                        | To licznik segmentów, nie osobne numery Seq/Ack liczone w bajtach. Brak składania strumienia, buforowania poza kolejnością i deduplikacji.                   |
| Retransmisje      | Ponowne wysłanie `lastSent`, stały timeout 1 s i limit 30 prób.       | Brak estymacji RTT/RTO, backoffu i powiązania timera z zakresem niepotwierdzonych bajtów.                                                                    |
| Zamykanie         | Flagi FIN/ACK i metoda `Close`.                                       | Brak poprawnych stanów zamykania, retransmisji FIN i obsługi RST. Sama deklaracja flagi nie oznacza jej implementacji.                                       |
| UDP               | Stała `UDP` w `model/packet.go:12`.                                   | Nie ma niezależnej ścieżki datagramowej. Nowe mapowanie LB wymaga SYN (`balancer/balancer.go:103`).                                                          |
| Czas i sieć       | Gorutyny, kanały, `time.Now`, `Sleep`, timery i tickery.              | Brak czasu wirtualnego, jawnych łączy i kolejek sieciowych. `sendClientPacketToServer` może odrzucać pakiet przez `default`, gdy odbiorca nie jest gotowy.   |
| Backend aplikacji | Reakcje na flagi i generowanie potwierdzeń w `server/server.go:156`.  | Brak żądań aplikacyjnych, czasu ich obsługi, puli pracowników i kolejki pracy. ACK TCP nie stanowi odpowiedzi aplikacji.                                     |
| Metryki           | Liczniki pakietów i połączeń, pole p95, pole CPU.                     | p95 mierzy SYN → FIN; CPU jest przeliczeniem liczby pakietów z 100 ms, z niespójną jednostką odniesienia. Brak prawidłowego p99, goodputu i okien czasowych. |
| Routing           | RR, Random i tablica przypisania klienta do backendu.                 | Algorytmy nie stosują wag. Rekurencyjny wybór może się nie zakończyć, gdy wszystkie backendy osiągną limit.                                                  |
| Lifecycle i drain | Usuwanie nieaktywnych klientów, flagi awarii i drainu.                | Nie wszystkie mapowania są usuwane. Warunek dopuszczania połączeń nie realizuje poprawnie samego drainu.                                                     |
| Health checks     | Proby i odpowiedzi przesyłane osobnymi kanałami.                      | Omijają model sieci i zasobów; stan fizyczny, obserwowane zdrowie i administracyjne wyłączenie nie są dostatecznie oddzielone.                               |
| NAT/SNAT/DSR      | Nazwy trybów w stanie.                                                | Nie ma implementacji odpowiednich translacji adresów, tras powrotnych ani odrębnej semantyki forwarding/proxy.                                               |
| Sterowanie        | Lokalne przełączanie algorytmu i kod obsługi wiadomości UI.           | Brak wydzielonego control plane'u, wspólnego kontraktu i adaptera. Czytanie komend WS jest zakomentowane w `http/hub.go:132`.                                |

Potwierdzone błędy, których nie należy przenosić do nowego modelu:

- Każdy segment dostaje rozmiar całego strumienia (`client/client.go:112`).
  Dzielenie całkowite pomija również niepełny ostatni segment.
- `retransmitSyn` istnieje, ale `EstablishConnection` nie uruchamia jej timera.
- Każdy ACK po stronie serwera może zostać uznany za ukończenie handshake.
  Duplikaty ACK zmieniają liczniki wielokrotnie, a kombinacje PSH|ACK i FIN|ACK
  trafiają w niewłaściwą gałąź. Potrzebny jest FSM, nie samo przestawienie `case`.
- FIN|ACK po stronie klienta wpada w obsługę zwykłego ACK.
- Kolejny SYN tego samego przepływu zwiększa licznik półotwartych połączeń.
- `ListenForResponse` może wywołać `Shutdown`, który czeka na zakończenie tego
  samego listenera przez `WaitGroup`.
- Niebuforowany `waitAck` z `default` może zgubić lokalne powiadomienie o ACK.
- Cleanup, usunięcie backendu i zabicie klienta pozostawiają część szybkich
  mapowań klient → backend.
- Chaos jest stosowany do odpowiedzi po jej przekazaniu klientowi, więc taki
  „drop” nie usuwa już dostarczonego pakietu.
- Porty są `int16`, chociaż zakres portów wymaga `uint16`; obecne generowanie
  portów 40000+ daje ujemne wartości w modelu.

Warto zachować koncepcje klucza przepływu, tablicy przypisań, interfejsu wyboru
backendu i wizualizacji. Wymagają odłączenia od kanałów, gorutyn i konkretnych
obiektów `client.Client` / `server.Server`.

### 1.2. Proponowany podział modeli

```text
scenariusz i generator ruchu L4
  → endpoint TCP klienta
  → lokalna ścieżka nadawcza klienta
  → łącze dostępowe klienta
  → FIFO właściwej strony LB → wspólny fizyczny odbiornik
  → odbiór i przetwarzanie hosta LB
  → model balancera i tablica przepływów
  → kolejka wyjścia LB i wspólny budżet forwardingu
  → łącze LB → backend
  → odbiór i przetwarzanie hosta backendu
  → endpoint TCP backendu
  → odbiór danych przez transport
  → ACK TCP
  → odpowiednia ścieżka powrotna do klienta
```

Wszystkie modele korzystają z jednego silnika zdarzeń. Integrację wspólnego
control plane przez kontrakt i adapter opisuje odłożona sekcja Future.
Wspólne fizyczne wejście jest już wdrożone. Uproszczony koszt obsługi hosta
opisuje 1.8.3; szczegółowe modelowanie RSS/NAPI pozostaje odłożone.

Trzeba oddzielić trzy byty:

- **Klient:** źródło ruchu o określonych parametrach; może generować połączenia.
- **Połączenie TCP:** identyfikacja i stan transportu lub mapowania.
- **Obciążenie:** liczba bajtów, tempo i czas generowania ruchu,
  bez modelowania operacji aplikacyjnych.

Obecny profil wiąże jednego klienta z jednym połączeniem i jednym strumieniem.
Ewentualny generator wielu połączeń na klienta pozostaje generatorem ruchu L4;
nie wymaga modelu żądań ani odzyskiwania operacji po awarii.

### 1.3. Silnik zdarzeń i wirtualny czas

Zdarzenie zawiera co najmniej czas wykonania, stabilny numer kolejny, rodzaj,
identyfikator obiektu i dane potrzebne do obsługi. Przykładowe rodzaje:

- utworzenie klienta, rozpoczęcie połączenia lub emisji danych;
- rozpoczęcie/zakończenie transmisji i dostarczenie pakietu;
- wygaśnięcie timera TCP;
- rozpoczęcie/zakończenie przetwarzania pakietu przez zasób hosta;
- awaria, powrót backendu lub zmiana jego wydajności;
- wysłanie proby, jej odpowiedź lub timeout;
- pobranie metryk, krok kontrolera i zastosowanie nowej konfiguracji.

Kolejkę przyszłych zdarzeń można zbudować jako kopiec minimum. Porządek bazuje
na czasie i numerze kolejnym. Trzeba jawnie ustalić obsługę granic, np. ACK
zaplanowany dokładnie na moment RTO; ewentualne priorytety są częścią specyfikacji
modelu i testów, a nie przypadkowym skutkiem implementacji.

Pętla, w pseudokodzie:

```text
dopóki istnieje zdarzenie nie późniejsze niż koniec eksperymentu:
    pobierz najwcześniejsze zdarzenie
    pomiń je, jeśli zostało unieważnione
    ustaw czas wirtualny na czas zdarzenia
    wykonaj zmianę stanu
    dodaj wynikające z niej przyszłe zdarzenia
```

Nie odliczamy pustych milisekund. Jeśli następne zdarzenie jest za 10 sekund
czasu symulacji, zegar może przeskoczyć do niego od razu. Obsługa zdarzenia
nie wykonuje blokującego oczekiwania na inny model.

Jeżeli scheduler Go zatrzyma pętlę na 100 ms czasu rzeczywistego, eksperyment
potrwa dłużej na komputerze, ale czasy pakietów w modelu nie ulegną zmianie.
Wszystkie mutacje stanu symulacji wykonuje jej właściciel — pętla zdarzeń.

Timery mogą być unieważniane numerem generacji: ACK zwiększa generację timera,
a późniejsze zdarzenie starego timeoutu rozpoznaje, że jest już nieaktualne.
Tożsamość musi uwzględniać również instancję połączenia, aby stary timer nie
zadziałał na nowym połączeniu używającym tego samego klucza.

Czas jest reprezentowany całkowitą liczbą jednostek, np. nanosekund. Nie wolno
planować zdarzeń w przeszłości. Silnik potrzebuje limitu zdarzeń i reguły końca,
żeby błąd lub cykl zdarzeń z zerowym opóźnieniem nie powodował nieskończonej pracy.

Kolejka zdarzeń nie jest kolejką pakietów na łączu ani buforem odbiorczym TCP.
Te ostatnie są osobnymi modelami zasobów i mają własne limity.

**TCP jako stan i zdarzenia:** połączenie jest obiektem modelu, a nie socketem
systemowym ani czekającą gorutyną. Przechowujemy stan jego endpointów,
przypisany backend, informacje o wysłanych i potwierdzonych danych oraz
identyfikatory timerów, odpowiednio do wybranych mechanizmów obecnego profilu TCP.
Reguły protokołu opisują, jak odebrany pakiet lub timeout zmienia ten stan.

Na przykład dostarczenie SYN uruchamia krótki handler backendu: aktualizuje
stan, tworzy pakiet SYN-ACK i przekazuje go do łącza. Łącze planuje przyszłe
dostarczenie. Handler od razu wraca do engine; odpowiedź ani timer nie wymagają
oczekiwania gorutyny. Sama podmiana zegara przy pozostawieniu pętli kanałowych
nie realizuje tego modelu.

**Współbieżność modelowanego świata:** jedna globalna kolejka przyszłych zdarzeń
obsługuje wszystkie endpointy, połączenia, łącza i zadania okresowe. Tysiąc
połączeń może pozostawać aktywnych jednocześnie, mimo sekwencyjnego wykonywania
handlerów. Wykonanie callbacku samo w sobie nie zużywa czasu wirtualnego;
modelowany koszt reprezentujemy stanem zasobu i przyszłym zdarzeniem zakończenia.

Liczba wirtualnych zasobów CPU ogranicza równoczesne przetwarzanie pakietów,
a nie liczbę otwartych połączeń TCP. Bufory TCP, kolejki pakietów na łączach
i kolejki przetwarzania hosta mają własne przeznaczenie; nie potrzebujemy
osobnej kolejki przyszłych zdarzeń na połączenie.

### 1.4. Generowanie klientów i obciążenia

Zamiast uruchamiać gorutynę dla każdego klienta, tworzymy jego stan i planujemy
pierwszą akcję. Generator może planować tylko najbliższe przyjście i dopiero
po jego wykonaniu następne, bez tworzenia milionów przyszłych zdarzeń naraz.

Konfiguracja powinna określać:

- liczbę lub proces pojawiania się klientów;
- docelową usługę TCP i politykę przydziału portów;
- intensywność i rozkład przyjść, w tym bursty i skoki obciążenia;
- liczbę bajtów strumienia TCP;
- tempo generowania danych, odstępy między segmentami i kierunki ruchu;
- liczbę równoczesnych połączeń oraz limity czasu ich działania;
- czas rozpoczęcia i zakończenia generowania ruchu.

Dwa osobne profile ruchu:

1. **Otwarty:** np. nowe połączenie co 10 ms, niezależnie od zakończenia
   wcześniejszych. Przeciążenie nie może po cichu przesuwać kolejnych przyjść.
   Osiągnięcie limitu równoczesnych połączeń ma jawny wynik.
2. **Zamknięty:** utrzymujemy określoną liczbę aktywnych transferów; zakończenie
   lub niepowodzenie transferu może uruchomić kolejny niezależny transfer,
   zgodnie z profilem generatora. Nie jest to wznowienie poprzednich danych.

Oczekiwanie na ACK lub timeout reprezentują stan i zdarzenia TCP,
nie blokujący odbiór z kanału. Generator nie zakłada odpowiedzi aplikacyjnej.

#### Rola seeda obecnie i w przyszłości

Seed wybiera powtarzalną sekwencję losowań, a nie nowy zestaw parametrów
scenariusza. Obecnie wpływa przede wszystkim na losowe straty na łączach
i wybór backendów w algorytmie `Random`. Przy Round Robin, zerowych stratach
i braku innych losowych operacji zmiana seeda nie zmienia wirtualnego przebiegu.
Powtórzenie tego samego seedu sprawdza powtarzalność; nie dostarcza nowej,
niezależnej realizacji warunków eksperymentu.

W przyszłych, jawnie losowych profilach seed może określać:

- odstępy między nowymi połączeniami, bursty oraz wybór grup klientów;
- rozmiary transferów i udział krótkich oraz długich strumieni;
- jitter opóźnień i okresy skorelowanych strat;
- cel i moment awarii, czas powrotu backendu oraz inne zakłócenia chaosu;
- czasy obsługi pakietów, jeśli profil hosta zakłada rozkład kosztów;
- opóźnienia i braki telemetrii, jeśli badamy kontroler z niepełnymi obserwacjami.

Ruch, koszty hostów, warunki ścieżek i awarie mają wstępne commity E5 po E4;
losowe braki lub opóźnienia telemetrii pozostają osobnym przyszłym rozszerzeniem.
Nie są to mechanizmy wdrażane przez runner serii. Rozkłady
kosztów hosta wymagają własnych założeń lub kalibracji; sam seed nie dodaje
modelowi realizmu ani nie wprowadza losowości do deterministycznych mechanizmów.

Losowość musi być kontrolowana przez seed, stabilne identyfikatory i osobne
strumienie dla ruchu, awarii, strat, opóźnień, kosztów hosta i polityki LB.
Zmiana algorytmu nie powinna przesuwać losowań generatora obciążenia ani
harmonogramu awarii. Dodanie odczytu metryki nie powinno zmieniać losowanych strat.
Ten sam seed nie gwarantuje jednak utraty tych samych pakietów przy różnych
politykach: zmiana ruchu i kolejności transmisji może zmienić przypisanie losowań.
Powtarzalność wymaga też deterministycznej kolejności zdarzeń i iteracji.

### 1.5. Nawiązanie TCP i przebieg transferu L4

Przykład ilustracyjny: forwarding L4, 5 ms opóźnienia w jedną stronę między
klientem a backendem przez LB, brak strat i oczekiwania w kolejkach. Pomijamy
tu czas serializacji i obsługi hostów dla czytelności. Payload mieści się
w jednym segmencie, a odbiorca potwierdza go bez delayed ACK.

| Czas wirtualny | Co wykonuje model |
| -------------- | ---------------- |
| 0 ms | Generator tworzy klienta i transfer. Klient przechodzi do SYN-SENT, wysyła SYN i planuje timer retransmisji. |
| 2,5 ms | SYN dociera do LB; algorytm wybiera backend i zapisuje mapowanie. |
| 5 ms | Backend odbiera SYN, tworzy stan SYN-RECEIVED i wysyła SYN-ACK. |
| 10 ms | Klient odbiera SYN-ACK, przechodzi do ESTABLISHED, wysyła ACK i dane. |
| 15 ms | Backend odbiera końcowy ACK i dane, przechodzi do ESTABLISHED i potwierdza odebrane bajty. |
| 20 ms | Klient odbiera ACK całego payloadu; kończy transfer danych i może rozpocząć zamykanie FIN/ACK. |

Każdy wiersz jest wynikiem obsługi zdarzeń, a nie rzeczywistego oczekiwania.
Osobno mierzymy czas handshake, dostarczenia i potwierdzenia danych oraz
zamknięcia połączenia. Nie dodajemy pracy aplikacji ani jej odpowiedzi.

Jeśli SYN, SYN-ACK lub dane zginą, zdarzenie dostarczenia nie następuje,
a odpowiedni timer może uruchomić retransmisję. Zwykły ACK nie ma własnego
timera retransmisji: utrata ACK powoduje np. ponowienie niepotwierdzonych danych
lub SYN-ACK i wygenerowanie kolejnego ACK. Dane zawierające poprawne potwierdzenie
mogą też zakończyć handshake po utracie osobnego końcowego ACK. Powtórzony segment
nie tworzy nowego połączenia ani nie zalicza ponownie tych samych bajtów.

Backend pozostaje ten sam przez życie połączenia. Zmiana wag nie przenosi
istniejącego strumienia TCP do innego backendu. Nieudane połączenie kończy
transfer; generator nie odtwarza ani nie wznawia jego danych na innym backendzie.

### 1.6. Proponowany zakres modelu TCP

**Zakres commitów 6–19 przed modelem hosta; BBR osobno w commicie 35.
Przed walidacją z ns-3 sprawdzimy granice klienta i TCP po dalszych rozszerzeniach,
review autora oraz poprawki i uzupełnienie testów.**
Obecny transport ma bajtowe Seq/Ack, bufor odbiorczy i reklamowane `rwnd`
oraz okno nadawcze z commita 8. Wiele segmentów może oczekiwać na potwierdzenie,
a ACK zwalnia ich potwierdzone zakresy. Commit 9 dodaje RTT, adaptacyjne RTO
i backoff; commit 10 dodaje cwnd i podstawy Reno. Rozbudowujemy te mechanizmy na obecnej
sieci z zerowym kosztem CPU. Model hosta dołączono w zakresach 20–22;
nie jest warunkiem rozpoczęcia prac nad TCP.

**Uzgodniona rozbudowa — aktualizacja 2026-10-29.** Poniższe mechanizmy
rozwijamy na podstawie specyfikacji wybranego profilu TCP. Kolejność
realizacji określa aktualny plan commitów; szczegółowy zakres i uproszczenia
danego mechanizmu doprecyzujemy przy jego implementacji. Celem jest
sensowne modelowanie przepływu, kolejek i strat, bez odtwarzania całego TCP
ani jego stosu kernelowego.

Proponowany ograniczony model bazowy:

- Stan każdego endpointu połączenia, handshake i sprawdzanie poprawności
  przejść. Liczniki połączeń wynikają ze zmian stanu, nie z liczby flag ACK.
- Numery Seq/Ack liczone w bajtach, z uwzględnieniem SYN i FIN. Osobno długość
  danych segmentu i długość pakietu używana w modelu sieci.
- Jeśli treść danych nie wpływa na badany scenariusz, wystarczą metadane
  i zakresy bajtów; nie trzeba przechowywać pełnych buforów każdego payloadu.
- Segmentacja ostatniego niepełnego fragmentu, kumulacyjne ACK, deduplikacja,
  porządkowanie danych i ograniczony bufor odbiorczy. Segment powyżej luki
  wywołuje ACK wskazujący następny oczekiwany bajt. Bufor danych poza kolejnością
  przechowuje same zakresy bajtów; ten zakres wdrożono w commicie 7.
- Jawne okno danych w locie; wiele segmentów może być wysłanych bez czekania
  na ACK każdego z osobna. Ilość danych w locie ogranicza mniejsze z `cwnd`
  i reklamowanego `rwnd`, z uwzględnieniem już wysłanych, niepotwierdzonych bajtów.
  Ewidencję niepotwierdzonych zakresów i częściowe ACK wdrożono w commicie 8;
  jego limit wynika z `rwnd`, a `cwnd` dołącza z Reno. Częściowy lub powtórzony
  ACK nie może zwolnić niewłaściwej części okna ani ponownie zaliczyć tych
  samych danych do ukończonego strumienia.
- Retransmisje handshake, danych i zamykania; właściwe unieważnianie timerów,
  backoff oraz limit prób/czasu. Docelowo estymacja RTO na podstawie RTT i jego
  zmienności, z pomijaniem niejednoznacznych pomiarów z retransmitowanych danych.
  Timer dotyczy najstarszych niepotwierdzonych danych, nie tylko ostatniego pakietu.
- Fast retransmit/recovery: powtarzające się ACK mogą wskazać brakujący segment
  przed timeoutem. Reguły wykrywania straty, retransmisji i zmiany okna muszą
  należeć do jednego wybranego uproszczonego profilu, np. bazowego Reno.
- Kontrolowane zamykanie, w tym FIN/ACK, odpowiednie stany oraz reset RST.
  FIN musi respektować kolejność danych; utrata pakietów zamykania również
  wymaga obsługi. Połączenie może istnieć jeszcze po potwierdzeniu całego payloadu,
  np. w TIME-WAIT.
- Osobne limity i timeouty połączeń półotwartych, ustanowionych i zamykanych.

**Window Scaling — implemented 2026-12-05, `cc6a3cd`:**

Optional `tcp.window-scaling` / native `fixed.tcp.windowScaling` retains the
16-bit wire window and negotiates separate SYN-only exponents from 0 to 14.
Both peers must offer scaling; omission by either peer retains an unscaled
window capped at 65,535 bytes. SYN/SYN-ACK windows remain unscaled.

The larger modeled receive buffer supports up to `65535 << 14`, or
1,073,725,440 bytes. Encoding rounds down; the sender still obeys both `rwnd`
and `cwnd`. SYN cookies authenticate the negotiated options. Scaling defaults
off, contiguous data is consumed immediately, and zero-window updates reopen
new-data transmission. Application read stalls and persist probes are omitted.

See the [implemented profile and examples](../visualizer/docs/language/tcp.md#receive-window).
Historical descriptions of commits 7–8 retain their original unscaled limit.

Można najpierw uruchomić stałe okno jako jawne uproszczenie i zweryfikować
niezawodność transportu. Przed badaniem zachowania TCP przy przeciążeniu sieci
potrzebny będzie wybrany model kontroli przeciążenia, np. ograniczony profil
Reno oparty na RFC 5681. Nie nazywamy dowolnego AIMD zgodnym z Linux TCP.

**Sprzężenie TCP z modelem hosta i sieci:**

- TCP nie zna RSS, budżetu NAPI, zajętości CPU ani obliczonego udziału pasma.
  Przekazuje pakiety do lokalnej ścieżki nadawczej i otrzymuje pakiety dopiero
  po przejściu przez łącza, kolejki i przetwarzanie hostów.
- Opóźniona obsługa wpływa na nadejście ACK, RTT i rytm kolejnych transmisji.
  Sam wzrost RTT nie oznacza automatycznego zmniejszenia `cwnd`; reakcja musi
  wynikać z wybranego algorytmu kontroli przeciążenia.
- Odległy drop nie jest natychmiastowym błędem zwracanym nadawcy. Jego skutki
  ujawniają się przez ACK, brak potwierdzenia, timeout i retransmisję. Fast
  retransmit/recovery opisujemy zgodnie z wybranym profilem protokołu.
- `rwnd` wynika z pojemności i zajętości bufora odbiorczego TCP. Zwalnianie
  odebranych bajtów ma jawną uproszczoną regułę odbiornika, np. natychmiastowe
  zwalnianie danych odebranych w kolejności. Zakres tej reguły ustalimy wraz
  z profilem TCP; nie dodajemy do niej modelu pracy aplikacji. `rwnd` nie jest
  kopią długości kolejki LB ani limitu przepustowości.
- ACK potwierdza przyjęcie bajtów przez transport. W symulatorze nie oznacza
  wykonania operacji aplikacyjnej ani utrwalenia danych.
- SYN, dane, ACK, FIN i retransmisje przechodzą przez odpowiednie zasoby sieci.
  NAT returns use the LB resources and grant. Implemented DSR/tunnel TCP returns
  instead cross backend/client access links without LB RX/TX/CPU/grants.
- ECN jest opcjonalnym mechanizmem wybieranym w profilu. Informacja o przeciążeniu
  przechodzi przez pakiety i ACK; szczegóły opisano poniżej.
- Delayed ACK realizujemy w commicie 19, na końcu mechanizmów TCP
  poprzedzających model hosta. Do tego czasu profil bazowy wysyła ACK od razu.
  BBRv1 was added separately in stage 4 (`7e4956f`).

Rozróżniamy przyjęcie pakietu przez lokalną kolejkę, rozpoczęcie transmisji,
dostarczenie z łącza oraz obsłużenie przez transport. Lokalne przyjęcie nie
gwarantuje dostarczenia. Obecne timery startują przy przekazaniu pakietu do
lokalnej ścieżki wysyłania; same zmiany kolejek nie powinny po cichu przenieść
ich startu na moment fizycznej transmisji. Dokładniejszy profil określi punkt
startu RTT/RTO i konsekwencje oczekiwania w lokalnych buforach.

Poza uzgodnionym zakresem pozostają pełna zgodność ze wszystkimi RFC, pozostałe
opcje TCP, Nagle, Fast Open i szczegóły kart sieciowych. SACK, klasyczne ECN,
Tahoe/Reno, NewReno, CUBIC, BBR oraz delayed ACK należą do uzgodnionego zakresu.
Aktualizacja 2026-12-03 dodaje do tego zakresu Window Scaling i opcjonalne PRR.
Zakres reordering, okna zerowego i arytmetyki zawijania numerów sekwencyjnych
trzeba jawnie określić w specyfikacji profilu. Ograniczenia należy egzekwować
walidacją konfiguracji lub poprawnie obsłużyć, zamiast pomijać je bez śladu.

**Algorytmy kontroli przeciążenia — commity 10–14 oraz BBR w commicie 35:**

- Jedno połączenie wybiera jeden algorytm: Reno, Tahoe, NewReno, CUBIC albo BBR.
  SACK, ECN i polityka ACK są osobnymi ustawieniami z jawnymi zależnościami.
  Wspólna warstwa dostarcza zdarzenia ACK, straty, timeoutu i sygnały ECN;
  reguły zmiany okna lub tempa należą do wybranego algorytmu.
- Interfejs ma uwzględniać `cwnd` oraz opcjonalne tempo i termin następnej
  transmisji. Wykrywanie strat, recovery, RTO i generowanie ACK zachowują
  własne odpowiedzialności. Przy pracach 10–11 wybieramy jawnie Reno;
  NewReno wdrożono jako osobny wariant w commicie 14; nie zmienia on
  dotychczasowego profilu klasycznego Reno.
- Tahoe służy jako historyczny profil porównawczy. Po fast retransmit wraca
  do slow start; Reno korzysta z fast recovery. Nie utożsamiamy Tahoe
  z całkowitym wyłączeniem kontroli przeciążenia.
- NewReno (14) opieramy na [RFC 6582](https://www.rfc-editor.org/rfc/rfc6582.html).
  Częściowy ACK w recovery potwierdza nowe dane, ale nie cały zakres wysłany
  przed wejściem w recovery. Nadawca retransmituje kolejny najstarszy brakujący
  segment i pozostaje w recovery; pełny ACK tego zakresu kończy recovery,
  a RTO uruchamia obsługę timeoutu. Pozwala to odzyskiwać wiele strat z jednego
  okna bez SACK. Szczegóły zmiany cwnd, granicy recovery i timera określamy
  według wybranego profilu RFC, bez automatycznego przenoszenia zmian do CUBIC.
  Zakres obejmuje wybór w konfiguracji, UI i raporcie oraz czytelne scenariusze
  jednej straty, dwóch strat w jednym oknie, częściowego ACK, zakończenia
  recovery i timeoutu. Wariant wdrożono w commicie 14; profil i ograniczenia
  opisuje sekcja wdrożenia powyżej.
- CUBIC wymaga określenia epok, wzrostu okna, regionu Reno-friendly,
  redukcji po przeciążeniu i zachowania po timeoutach według RFC 9438.
  HyStart/HyStart++ określamy osobno w profilu.
- BBR is implemented as the Linux-v4.19-pinned BBRv1 model (`7e4956f`). It
  estimates unique delivery rate and min RTT from sender observations, with
  startup/drain/probeBW/probeRTT and virtual pacing for new data and retries.
  It does not read the engine's known bottleneck rate. ECN and PRR combinations
  are rejected; TSO/GSO and long-term policer detection are omitted. This is not
  BBRv2/v3 or a claim of scientific agreement with Linux TCP. See
  [the pinned profile and limits](../visualizer/docs/language/tcp.md#bbrv1).

**PRR — implemented 2026-12-05, `ad17406`:**

Optional `tcp.recovery prr` implements RFC 9937 sections 6.1–6.4 with a
conservative SafeACK check. `classic` remains the default. PRR meters new data
and retransmissions toward the selected CC target; SACK still chooses missing
ranges. Reno/NewReno/CUBIC require enabled SACK and fast retransmit. BBR,
Tahoe and none reject PRR rather than silently switching algorithms.

If the peer declines SACK, the actual connection uses classic cumulative-ACK
recovery. Reports distinguish requested/actual recovery, `prr-rfc9937`, fallback
reason and episode counters. RTO clears PRR credit. No-SACK PRR estimation and
Limited Transmit are omitted. RFC 9937 supersedes the older RFC 6937 proposal;
using ns-3 documentation as a reference is not a scientific comparison run.
See [recovery defaults and limits](../visualizer/docs/language/tcp.md#recovery).

**SACK — commit 17:** negocjacja SACK-permitted w handshake, ograniczona
liczba bloków odebranych zakresów oraz ewidencja tych zakresów u nadawcy
(scoreboard). Wybrana procedura odzyskiwania bazuje na RFC 6675;
samo przesyłanie bloków nie wystarcza. ACK kumulacyjne nadal określa ciągły
potwierdzony prefiks. Dane wskazane przez SACK zachowujemy do kumulacyjnego
ACK. Rozmiar opcji SACK wliczamy do modelowanego rozmiaru pakietu.

Profil wdrożenia 17 — 2026-11-03: `tcp.sackEnabled` jest osobnym przełącznikiem,
domyślnie wyłączonym. Obsługiwane pary to Reno, NewReno i CUBIC z włączonym
fast retransmit; pozostałe konfiguracje odrzuca walidator. Handshake ustala
użycie SACK na czas połączenia. Backend raportuje do czterech scalonych zakresów,
z zakresem ostatnio odebranych danych na początku; wysłane ACK mają własne kopie
bloków. Brak bloku w kolejnym ACK nie usuwa wcześniejszej wiedzy nadawcy.

Nadawca wybiera brakujące zakresy na podstawie dowodów straty, zachowuje stałą
granicę recovery i liczy `Pipe`, zamiast utożsamiać wszystkie niepotwierdzone
kumulacyjnie bajty z danymi nadal podróżującymi. Uwzględnia nowe dane, ostrożne
retransmisje i pojedynczą kwalifikującą się retransmisję rescue z RFC 6675.
Reno/NewReno zmniejszają próg według połowy flight, CUBIC zachowuje redukcję 0,7;
SACK recovery używa zmniejszonego okna bez dodatkowego +3 MSS. Dotychczasowe
recovery Reno/NewReno/CUBIC nie uruchamia równolegle własnego wyboru retransmisji.

Po RTO odrzucamy poprzednie raporty SACK i ponawiamy najstarsze niepotwierdzone
dane. Nowy epizod fast recovery czeka na kumulacyjne potwierdzenie starego flight.
Bufor odbiorczy sam nie wycofuje wcześniej przyjętych danych (brak aktywnego
reneging); reset nadawcy po RTO zachowuje konserwatywną ścieżkę odzyskiwania.
Retransmisje recovery restartują RTO zgodnie z dopuszczonym wariantem RFC 6675 §6.
Karn, backoff, kończenie transferu i liczenie payloadu pozostają osobnymi regułami.
Profil nie obejmuje D-SACK, Limited Transmit, timestampów ani zawijania SEQ.
Domyślnie ACK wychodzi po każdym segmencie; opcjonalny delayed ACK dodano w commicie 19.
Raport i manifest zapisują wybór SACK, a wersja modelu to `tcp-sack-v1`.

Przeglądy wdrożenia: niezależne code review, poprawki, code quality review,
uproszczenia i końcowe code review. Testy regresji obejmują kolejność callbacków
postępu przy synchronicznych ACK, FIN przed odpowiedzią na naprawę, nowe bloki
SACK ze spóźnionych ACK i świeże potwierdzenia w retransmisjach FIN. Pełne testy
Go oraz testy frontendu, lint, sprawdzenie typów i build przeszły. Pomiary
wydajności wcześniejszych profili zachowujemy bez nadpisywania.

**ECN — zakres 18 wdrożony lokalnie, 2026-11-04:**

1. `tcp.ECNenabled` jest domyślnie wyłączone; wymaga Reno, NewReno, Tahoe
   albo CUBIC. `model.ECN` przenosi jeden kod IP: NotECT, ECT0, ECT1 lub CE.
   ECE/CWR pozostają flagami TCP. Negocjacja SYN/SYN+ACK ma fallback do TCP
   bez ECN, a balancer zachowuje metadane na każdym modelowanym odcinku.
2. Kolejki mają niezależną politykę `queuePolicy`: dotychczasowe `tailDrop`
   (również pusta/niepodana wartość) albo `threshold`. Próg
   `congestionThresholdPercent` wynosi 0–100%, a prawdopodobieństwo wyboru
   `congestionSignalProbability` 0–1. Świeże ustawienia formularza i CLI
   sugerują 80%/1, ale sama polityka pozostaje wyłączona. Jawne zero zachowujemy
   podczas normalizacji, zapisu i ponownego wczytania scenariusza.
3. Zapełnienie liczymy w miejscach oczekującej kolejki, razem z przychodzącym
   pakietem; bez aktualnej transmisji i podróży pakietów. Próg zaokrąglamy w górę.
   Przy 100% ostatni wolny slot może już sygnalizować przeciążenie. Losowanie
   odbywa się tylko przy rzeczywistym oczekiwaniu i osiągniętym progu.
   Wybrany pakiet ECT dostaje CE, NotECT jest odrzucany wcześniej, istniejące
   CE zachowujemy bez ponownego naliczania oznaczenia. Pełna kolejka zawsze
   odrzuca nowy pakiet, niezależnie od ECN; pojemność zero oznacza brak czekania.
4. Politykę wykonuje dokładnie jeden właściciel FIFO: Link, Input lub Output.
   `TransmitECN` przekazuje końcowe oznaczenie w callbacku przybycia;
   `TryStart` nie oznacza ponownie. Losowania AQM i strat mają osobne strumienie
   zależne od seeda/ID zasobu. Dodatkowy RNG tworzymy tylko dla 0 < p < 1.
5. Odbiorca powtarza ECE do poprawnego CWR; CWR+CE rozpoczyna nowy sygnał.
   Nadawca ma osobne `OnECN`: Reno/Tahoe/NewReno zmniejszają okno o połowę,
   CUBIC stosuje beta=0,7. Reakcja na to samo okno danych nie jest powtarzana,
   ale ECN nie blokuje naprawy strat przez fast retransmit i SACK. Utrata samej
   retransmisji jest nowym sygnałem przeciążenia. Przy cwnd=1 MSS dodatkowy
   timer ogranicza nowe dane i stosuje backoff przy utrzymującym się ECE.
6. Klasyczny profil według RFC 3168: nowe dane po negocjacji są ECT0,
   czyste ACK, SYN/FIN i retransmisje są NotECT. CWR niesie pierwszy nowy
   segment po redukcji, nigdy jego retransmisja. ECN nie usuwa problemu
   przeciążonej drogi ACK ani nie zastępuje retransmisji przy faktycznej stracie.

Raporty CLI i topologia pokazują oznaczenia CE oraz wczesne odrzucenia.
`CongestionDropped*` jest podzbiorem `QueueDropped*`; tych liczników nie sumujemy.
Stany TCP pokazują negocjację, odebrane CE, ECE, CWR i liczbę reakcji nadawcy.
Frontend zawiera przełącznik ECN, ustawienia polityki łączy/ingress, tooltipy
i scenariusz `ecn-congestion`. Parametry można też ustawiać w profilach
i kierunkowych nadpisaniach; przykład jest w `examples/scenarios/`.

Walidacja wdrożenia: pełne testy Go, `go vet`, build; 136 testów frontendu,
lint, sprawdzenie typów i build. Testy obejmują wszystkie cztery algorytmy CC,
trzech właścicieli kolejek, fallback, ECE/CWR, straty/SACK, minimalne okno,
granice czasu i zachowanie jawnego zera. W pięciu scenariuszach ECN off wyniki
są identyczne z wcześniejszą binarką po pominięciu czasu rzeczywistego i nowych
nieaktywnych parametrów kolejek. Przebieg w przeglądarce potwierdza import,
Start, usunięcie błędu ECN+none po wyborze Reno oraz liczniki w topologii/WS.
Wykonano code review, poprawki, code quality review, poprawki i końcowe review.

Podstawa profilu: [RFC 3168, §5–6.1.5](https://www.rfc-editor.org/rfc/rfc3168.html)
oraz [RFC 9438, §4.6](https://www.rfc-editor.org/rfc/rfc9438.html#section-4.6).
The occupancy-threshold policy above remains available. Stage 5 (`cbc6a72`)
also implements fixed per-packet sojourn-threshold signaling at dequeue,
excluding serialization and travel. CE-capable packets are marked; selected
Not-ECT packets drop before service. Original enqueue timestamps and hard
overflow are retained across queue owners. Neither profile is RED/CoDel or a
full IP model. See [AQM behavior and counters](../visualizer/docs/language/queues.md).

W porównaniu ECN on/off utrzymujemy tę samą politykę AQM i progi; zmienia
się oznaczanie zamiast odrzucania pakietów zdolnych do ECN. Osobno porównujemy
AQM z obecnym tail drop. Liczymy CE, ECE, CWR, dropy według przyczyny oraz
zmiany okna/tempa. DCTCP, L4S i Accurate ECN wymagają osobnego zakresu.

**Delayed ACK — commit 19, wdrożony 2026-11-05:** `tcp.delayedAck` ma pola
`enabled` (domyślnie false), `segmentsPerACK` (1–2, domyślnie 2) oraz
`maxDelayNanoseconds` (dodatni, maksymalnie 500 ms, domyślnie 40 ms).
Każdy nowy, ciągły segment danych liczy się do progu, również krótki.
Timer zaczyna się od pierwszego segmentu i kolejne dane go nie przesuwają.
Odbiorca nie zna końca obciążenia klienta: ostatni samotny segment czeka na timer.
Duplikaty, dane poza kolejnością/oknem, częściowe nakładanie, wypełnienie luki,
SYN/FIN oraz nowe poprawne CE otrzymują odpowiedź od razu. Natychmiastowe ACK
po nowym CE jest jawną polityką tego profilu, nie uniwersalnym wymogiem RFC.
ACK powstaje przy wysyłaniu z aktualnym ACK/rwnd/SACK/ECE. Zakończenie lub
usunięcie połączenia anuluje timer; nie ma gorutyny ani oczekiwania czasu rzeczywistego.
Podstawa: [RFC 5681 §4.2](https://www.rfc-editor.org/rfc/rfc5681.html#section-4.2).

Raport i topologia pokazują liczbę samodzielnych ACK backendu oraz część wysłaną
po timerze; liczniki nie obejmują SYN+ACK i FIN+ACK. Profil eksperymentu nazywa
się `tcp-delayed-ack-v1`. Testy obejmują pary segmentów, samotny/krótki segment,
luki, ECN/SACK, anulowanie i synchroniczne callbacki. Wyłączony mechanizm
zachowuje poprzedni przebieg: potwierdzono identyczne wyniki pięciu zamrożonych
scenariuszy po pominięciu nowych metadanych i czasu rzeczywistego.

Delayed ACK to kompromis: mniej pakietów ACK może oznaczać dłuższy transfer.
Przykład: `cwnd` pozwala wysłać tylko jeden segment, a odbiorca czeka na dwa
segmenty albo na timer 40 ms. Nadawca czeka na ACK, zanim wyśle drugi segment,
więc ACK wychodzi dopiero po timerze. Transfer może przez to ponosić dodatkowe
40 ms oczekiwania na każdy segment. Takie małe `cwnd` występuje np. po RTO;
podobną zależność może powodować małe `rwnd`. Domyślne 40 ms jest wyborem
tego profilu. Przy większym oknie drugi segment może
dotrzeć bez czekania na ACK pierwszego i uruchomić potwierdzenie obu.
W eksperymentach porównać liczbę ACK, goodput i czas transferu przy małych
oraz dużych oknach; mniejsza liczba pakietów nie gwarantuje lepszego wyniku.

Do eksperymentów służy `tcp.congestionControl.maximumWindowSegments`: zero
oznacza brak dodatkowego limitu, a np. 1 ogranicza prawdziwe `cwnd` do 1 MSS
we wszystkich algorytmach. Nie zmienia to `rwnd`; tryb CC `none` z dodatnim
limitem jest niepoprawną konfiguracją. Preset „Delayed ACK with a one-segment
window” ustawia 16 klientów Reno, limit 1 MSS i duży bufor odbiorcy. Pomiary
delayed ACK porównują również limit 2 MSS i segmenty generowane co 100 ms;
pełny raport trafia do `perf-results.md`.

Pomiar 2026-11-05: 260 konfiguracji, po pięć pomiarów i jedną rozgrzewkę,
czyli 1300 pomiarów i 260 rozgrzewek. Wszystkie powtórzenia były deterministyczne,
osiągnęły horyzont i nie dotknęły limitu zdarzeń; nie było nieudanych transferów,
ale część pozostawała w toku. Dla 16 klientów Reno, bez strat i ECN,
stałe `cwnd = 1 MSS` daje 4,077 → 0,372 MB/s czasu wirtualnego po włączeniu
delayed ACK (−90,87%). Przy 2 MSS jest to 8,151 → 8,135 MB/s i około połowa ACK.
Przy odstępie segmentów 100 ms oba warianty dają 0,163 MB/s; timer opóźnia ACK,
lecz nie spowalnia źródła. Zwykły skończony transfer Reno bez strat kończy się
średnio w 1,132 → 1,180 s mimo identycznego goodputu przez całe 180 s.
Pomiary opisują ten profil TCP i jeden seed, nie ogólne zachowanie Linux TCP.
Pełne tabele, jednostki, hardware, hash binarki i interpretacja są w sekcji
„Follow-up: 2026-11-05, scope 19 delayed ACK” pliku `perf-results.md`.

**Ręczne MSS — dodatkowy zakres po 19, 2026-11-05:** `tcp.mssBytes` ustala
efektywny limit payloadu jednego segmentu dla całego scenariusza, domyślnie 1024 B.
Zakres modelu to 1–65495 B (miejsce na stałe nagłówki IPv4/TCP). To jawne
ustawienie profilu; model nie dodaje opcji MSS w SYN ani odkrywania MTU ścieżki.
Podpowiedzi 1460/1452/536/8960 B wyliczono dla IPv4 i MTU 1500/1492/576/9000;
same nazwy nie dodają modelu Ethernet, PPPoE ani narzutu warstwy 2.
Frontend ma pole z listą podpowiedzi i możliwością wpisania własnej wartości.
CLI przyjmuje `-tcp-mss`, a raport zapisuje efektywne `tcp.mssBytes`.

Okna podawane w segmentach przeliczamy przez wybrane MSS; progi podawane
w bajtach zachowują swoją jednostkę. Walidacja sprawdza m.in. próg co najmniej
2×MSS i przepełnienie mnożenia liczby segmentów. MSS oraz konfigurację CC
stosujemy razem, aby nie sprawdzać nowej wartości przeciwko starym 1024 B.
Workload `packets` nadal oznacza jednostki payloadu po 1024 B, gdy `bytes=-1`.
Odstęp segmentów dotyczy rzeczywistych nadań, więc przy dodatnim odstępie
zmiana MSS zmienia również oferowane tempo bajtów. Testy sprawdzają wszystkie
pięć rozmiarów, krótki ostatni segment, mniejsze `rwnd`, straty, SACK i delayed ACK.
Wersja profilu to `tcp-manual-mss-v1`. Krótki pomiar porównał pięć rozmiarów
w dwóch scenariuszach: 30 pomiarów i 10 rozgrzewek w 22,16 s rzeczywistych.
Wszystkie warianty skończonego transferu dostarczyły 16 MiB i ukończyły 16/16
połączeń. W skróconym stress teście MSS 536 B dało 1994 dropy na wejściu LB
i pięć fast retransmisji; pozostałe rozmiary nie miały dropów. To wpływ większej
liczby pakietów mieszczących się w tym samym oknie bajtowym na FIFO 4096 miejsc.
Pełne tabele i ograniczenia krótkiego pomiaru zapisano w `perf-results.md`.
Domyślne MSS 1024 porównano w trzech scenariuszach z binarką z commita
`b30e530`: pełne wyniki wirtualne są identyczne po pominięciu czasu rzeczywistego
i nowego pola MSS. Zakończono code review, poprawki, code quality review,
poprawki oraz final code review; pełne testy Go, vet i 144 testy frontendu przechodzą.

**Wierność profilu i eksperymenty z wyłączaniem mechanizmów:**

- Najpierw powstaje możliwie wiarygodny, jasno opisany profil referencyjny.
  Każdy mechanizm sprawdzamy podczas implementacji; późniejsze porównania
  z ns-3 i Linux TCP sprawdzają również przebieg okien, ACK i odzyskiwania,
  nie tylko końcowy goodput. Wersje algorytmów i ustawienia muszą odpowiadać
  referencji; sama nazwa profilu nie oznacza poprawności.
- Oddzielamy transport, kontrolę przeciążenia, recovery, generowanie ACK
  i politykę kolejek. Zależności opcji walidujemy; nie każda kombinacja
  przełączników stanowi poprawny wariant TCP. Wariant bez kontroli
  przeciążenia jest jawnym eksperymentem z ograniczonym stałym oknem.
- Usunięcie mechanizmu ma określony zamiennik: SACK off pozostawia ACK
  kumulacyjne, delayed ACK off daje ACK natychmiastowe, adaptacyjne RTO off
  używa jawnego timeoutu stałego. ECN off nadal respektuje AQM i dropy.
  Profile wybieramy przed uruchomieniem i zapisujemy efektywne ustawienia,
  wersję modelu oraz wspierane kombinacje w konfiguracji i raporcie.
- Najpierw zmieniamy pojedynczy mechanizm przy tej samej topologii i ruchu,
  następnie badamy interakcje, np. SACK ze stratami i delayed ACK z małym
  oknem. Porównujemy też trafność wyboru polityki LB. Zachowujemy wiele
  seedów; ich zgodność nie gwarantuje identycznych strat konkretnych pakietów.
- Osobno mierzymy błąd wyników, czas wykonania, zdarzenia i pamięć.
  Wyłączenie mechanizmu może pogorszyć odzyskiwanie i zwiększyć pracę silnika.
  Sama ablacja nie gwarantuje przyspieszenia. Agregacja zdarzeń, poziomy
  szczegółowości i adaptive fidelity są odłożonym
  [badawczym Future Work](#future-work-modele-low-i-medium-oraz-adaptive-fidelity).

Podstawa specyfikacji do przypięcia w profilach:

- [TCP i stany](https://www.rfc-editor.org/rfc/rfc9293.html),
  [Reno i ACK](https://www.rfc-editor.org/rfc/rfc5681.html),
  [NewReno](https://www.rfc-editor.org/rfc/rfc6582.html),
  [RTT/RTO](https://www.rfc-editor.org/rfc/rfc6298.html).
- [Opcje SACK](https://www.rfc-editor.org/rfc/rfc2018.html),
  [SACK recovery](https://www.rfc-editor.org/rfc/rfc6675.html).
- [Klasyczne ECN](https://www.rfc-editor.org/rfc/rfc3168.html).
- [CUBIC](https://www.rfc-editor.org/rfc/rfc9438.html).
- [Linux v4.19 BBRv1](https://github.com/torvalds/linux/blob/v4.19/net/ipv4/tcp_bbr.c)
  and [delivery sampling](https://github.com/torvalds/linux/blob/v4.19/net/ipv4/tcp_rate.c)
  pin the implemented model. BBRv2/v3 remain separate, unsupported profiles.
- [RFC 7323](https://www.rfc-editor.org/rfc/rfc7323.html#section-2) pins Window Scaling;
  [RFC 9937](https://www.rfc-editor.org/rfc/rfc9937.html#section-6) pins PRR.

### 1.7. Odłożone rozszerzenie: UDP

**Poza bieżącymi założeniami — 2026-11-19.** Poniższa koncepcja pozostaje
na przyszłość, bez planowania implementacji w aktualnym zakresie TCP.
Referencja dla ewentualnego rozszerzenia: [RFC 768](https://www.rfc-editor.org/rfc/rfc768.html).

- Datagram jest samodzielną jednostką danych, zachowującą granice wiadomości.
- Scenariusz może przewidywać ruch jednokierunkowy albo generatory datagramów
  w obu kierunkach, bez modelu żądań i odpowiedzi aplikacyjnych.
- Pierwszy datagram może utworzyć mapowanie przepływu do backendu; nie ma SYN,
  handshake, transportowego ACK, FIN ani retransmisji właściwych TCP.
- Proponowany profil LB utrzymuje backend dla danego klucza przepływu do
  wygaśnięcia skonfigurowanego timeoutu bezczynności.
- Odbiór datagramu zaliczamy w endpoincie docelowym; utrata może dotyczyć obu
  kierunków. Nie dodajemy retransmisji ani wznawiania utraconych datagramów.
- Pierwszy profil nie musi modelować fragmentacji IP. Wtedy należy ustalić
  maksymalny rozmiar datagramu zgodny z modelowaną ścieżką i odrzucać
  nieobsługiwane konfiguracje. Dzielenie datagramu nie może udawać natywnego UDP.

### 1.8. Łącza, kolejki i zasoby hostów

Każde skierowane łącze ma przepustowość, czas podróży pakietu, skończoną kolejkę
FIFO i jawny model strat. Jeden możliwy model to drop-tail: po zapełnieniu
kolejki nowo przychodzący pakiet jest odrzucany.
W wyjściach `LB → cel` tę jedną kolejkę przechowuje komponent obsługi wyjść,
zgodnie z 1.8.2. Konfiguracja i telemetria opisują ten sam bufor; nie dodajemy
osobnej pojemności kolejki Link dla tego samego oczekiwania.
Pojemność tego FIFO wynika ze znormalizowanego `FromLoadBalancer.QueueCapacity`
danego endpointu: defaults sieci → profil → nadpisanie kierunku. Globalny fallback
stanowi `network.defaults.queueCapacity`, na który mapują się dotychczasowe
`-link-queue` i `linkQueue`. Usuwamy redundantne
`resources.loadBalancer.queueCapacity`; nie stosujemy minimum dwóch limitów
opisujących ten sam bufor. Ingress pozwala jawnie nadpisać pojemność przez
`ingress.queue`. Zaplanowany etap 1 dodaje dziedziczenie `defaults.queue`,
gdy takiego nadpisania nie podano, zamiast obecnego niezależnego defaultu `1024`.

```text
czas transmisji = liczba bitów pakietu / przepustowość w bitach/s
czas dostarczenia = początek transmisji + czas transmisji + packetTravelTime
```

Początek transmisji uwzględnia wcześniejsze pakiety czekające na tym samym
łączu. Pakiet nie otrzymuje stałego „sztucznego p95”; opóźnienie wynika
z przejścia przez modele. Jeśli uwzględniamy nagłówki protokołów, ich bajty
wchodzą do czasu transmisji, ale nie do goodputu unikalnego payloadu.

Backend jest endpointem transportu, odbierającym dane i generującym pakiety
protokołu, np. ACK TCP. Jego ewentualny profil hosta opisuje koszt przetwarzania
pakietów i bufory transportowe, bez kolejki operacji i pracowników aplikacji.
Pełne bufory i kolejki mają jawne skutki: drop pakietu lub ograniczenie okna
odbiorczego zgodnie z ich rolą. Timeout klienta nie informuje automatycznie
backendu o zamknięciu połączenia; niezależny lifecycle opisuje 1.12.

Jeśli badamy przeciążenie samego balancera, potrzebny jest również model jego
zasobów: koszt obsługi pakietu, kolejka i limity tablicy przepływów. Wariant
idealizowany z zerowym kosztem LB trzeba oznaczyć; nie daje on podstaw do
wniosków o maksymalnej wydajności urządzenia.

#### 1.8.1. Aktualna topologia i zasoby wejścia

**Wdrożony konsensus z 2026-10-23 — dwie strony LB, jeden limit RX.**
Każdy klient i backend ma własne łącza w obu kierunkach. Przy LB ruch przychodzący
trafia do dwóch osobnych FIFO: od klientów oraz od backendów. Oba FIFO obsługuje
jeden fizyczny odbiornik. Nie wydzielamy procentów ani stałych limitów dla stron.

```mermaid
flowchart LR
    c["Klienci<br/>własne łącza w obu kierunkach"] <--> front["Strona klientów"]
    subgraph lb["Load balancer"]
        front --> cq["FIFO od klientów"]
        back["Strona backendów"] --> bq["FIFO od backendów"]
        cq --> rx["Jeden wspólny RX<br/>najstarsza głowa FIFO"]
        bq --> rx
        rx --> routing["Wybór backendu / istniejące przypisanie"]
        routing --> tx["FIFO per cel<br/>jeden wspólny budżet Egress"]
        tx --> front
        tx --> back
    end
    back <--> b["Backendy<br/>własne, również różnej szybkości łącza"]
```

**Granica uproszczenia topologii — 2026-10-31.** Obecny graf pokazuje logiczne
łącza klient ↔ LB ↔ backend. Ich bitrate, czas podróży, kolejki i straty mogą
przybliżać warunki na fizycznej trasie przez kilka urządzeń. Nie oznacza to
jednak wiernego zastąpienia wielu kolejek jedną. Wspólne zasoby LB są jawne,
ale pośrednie switche, współdzielone uplinki między szafami i alternatywne
trasy nie są obecnie osobnymi zasobami modelu.

Przykładowo dwa backendy mogą mieć osobne logiczne łącza, choć w rzeczywistej
sieci korzystają z tego samego przeciążonego łącza między switchami. Samo
ustawienie ich bitrate nie odtworzy tej zależności. To istotne uproszczenie
topologii, którego wpływ na wyniki trzeba sprawdzić dla pytania badawczego.

**Illustrative aggregation — implemented in `66032f3`, UI integration 2026-12-05:**

Client/backend branches meet at view-only guides. These add no simulated switch,
hop, queue, delay, capacity or counters. Real access-link IDs and counters stay
unchanged; guide selection opens the existing LB inspector instead of inventing
an inspection target. The diagram shows the selected sharing profile once at LB.

The implemented mode-aware UI draws direct TCP return around LB for DSR/tunnel while
retaining backend-to-LB health/report paths. Separate resources expose their
actual RX/TX limits; the abstract grant remains one shared budget. These UI
adaptations passed Planned/Live browser checks for DSR/separate/WFQ, including
selection of the real LB through a guide, and do not modify packet delivery.

**Wybór backendu i wybór trasy to dwie decyzje.** Nasz LB przypisuje połączenie
do endpointu TCP. Algorytmy równoważenia tras wybierają drogę do tego samego
endpointu. Zmiana drogi zachowuje stan połączenia na backendzie, choć może
zmienić RTT, kolejność pakietów i straty. Inny backend zwykle nie posiada tego
stanu; nie traktujemy przeniesienia aktywnego TCP jako zwykłej zmiany trasy.

Jeżeli LB i backend stoją przy jednym switchu, wybór trasy może nie mieć
znaczenia. W większej sieci leaf–spine serwer może mieć jeden najbliższy switch
szafy, a między szafami nadal istnieje wiele dróg. Poniższy schemat pokazuje
możliwe rozszerzenie fizycznej topologii, nie obecny graf runtime:

```mermaid
flowchart LR
    lb["LB"] --> leafA["Switch szafy A"]
    leafA --> spine1["Spine 1"]
    leafA --> spine2["Spine 2"]
    spine1 --> leafB["Switch szafy B"]
    spine2 --> leafB
    leafB --> backend["Ten sam backend"]
```

Rozbudowę o jawne switche, współdzielone łącza i wiele tras rozważyć jako
przyszły profil topologii. Nie jest warunkiem obecnego badania wyboru backendów
ani dodatkowym zadaniem w bieżącej liście commitów. Kontekst metod trasowania
i narzędzi referencyjnych zapisano w 1.15.1.

**Obiekty i własność:**

- Klient definiuje moment startu, ilość danych i przerwy nadawcy. Połączenie
  przechowuje stan TCP. Łącze jest skierowaną ścieżką, a nie gorutyną ani TCP.
- Dla N klientów i M backendów graf zasobów ma N + M + 1 węzłów
  i 2N + 2M strzałek. Zaplanowane punkty agregacji i ich odcinki graficzne
  objaśniają ten model; nie zwiększają liczby modelowanych zasobów ani łączy.
- `network.Ingress` zarządza dwoma `network.Input` i jednym fizycznym `Link`.
  FIFO należą do Input; Link wykonuje transmisję, podróż i stratę bez drugiego
  bufora tego samego oczekiwania. Fizyczny odbiornik jest zasobem LB.
- Wspólny bitrate RX ogranicza sumę całego ruchu przychodzącego: SYN, ACK,
  danych, FIN i retransmisji po obu stronach. Druga kolejka nie podwaja bitrate.
- `resources.loadBalancer.ingress.queueCapacity` oznacza liczbę miejsc
  **w każdym FIFO**. Wartość 1024 daje 1024 miejsca od klientów i 1024 od
  backendów. Aktywna transmisja i pakiety w podróży nie zajmują tych miejsc.
- Limit zero dopuszcza tylko natychmiastowy start wolnego odbiornika. Pełne
  FIFO odrzuca nowy pakiet tej strony; wolne miejsca drugiej pozostają dostępne.
- Odbiornik wybiera najstarszą głowę obu FIFO według globalnej kolejności
  przyjęć. Jeden nadajnik serializuje pakiety. Nie ma wag, DRR ani gwarancji
  równego udziału klientów. Gdy druga strona jest pusta, pierwsza używa całości.
- Egress zachowuje osobne FIFO per cel i jeden wspólny budżet forwardingu
  dla wyjść do klientów oraz backendów. Wizualnie są to dwie strony, lecz
  nie scala to ich fizycznych kolejek i nie rezerwuje pasma.

**Przebieg pakietu i ograniczenia bieżącego modelu:**

1. Endpoint nadaje przez własne łącze dostępowe. Dopiero po jego transmisji
   i podróży następuje próba przyjęcia do odpowiedniego FIFO przy LB.
2. Wspólny RX wykonuje transmisję według swojego bitrate, a potem dodatkowy
   czas podróży i ewentualną stratę. To zachowuje dotychczasowy koszt wejścia;
   zmiana grafu go nie usuwa. Dopiero dostarczenie uruchamia handler LB.
3. Nowy SYN powoduje wybór backendu i zapis przypisania; dalsze pakiety
   korzystają z przypisania. To osobna decyzja od wyboru FIFO do obsługi.
4. Pakiet czeka w FIFO wyjścia do właściwego endpointu. Egress wybiera
   najstarszą gotową głowę, wymagając wolnego łącza oraz wspólnego budżetu.
   Zajęte wyjście nie blokuje gotowych gałęzi. Łącze celu ma własny bitrate,
   czas podróży i straty, również różny dla każdego backendu.
5. Całość działa przez zdarzenia czasu wirtualnego i callbacki, bez gorutyn
   modelujących endpointy i bez odpytywania kolejek klientów.

Przy 100 klientach i 10 backendach istnieje 100 FIFO dostępów klientów,
10 FIFO powrotów backendów, dwa FIFO przed wspólnym RX oraz 110 FIFO wyjść LB.
To bufory modelu sieci; nie są kolejkami RSS/NAPI kernela. Przed handlerem LB
działa opcjonalny zasób CPU z 1.8.3, domyślnie z kosztem 0.
This paragraph describes the default shared/FIFO profile. Separate full-duplex
resources are implemented in LB-NIC (1.8.2a); drivers and kernel internals remain
outside that profile.

**Przeciążenie:** 10 Gbit/s rzeczywistego dopływu klientów do RX 1 Gbit/s
zapełnia ich FIFO i powoduje Tail Drop. Nie przepuszczamy mechanicznie co
10. pakietu. Krótkie bursty mogą poczekać. Odpowiedzi backendów zachowują własne
miejsca, ale czekają na ten sam odbiornik i mogą też przepełnić swój bufor.

Transport ogranicza nowe dane przez rwnd i, domyślnie, cwnd podstawowego Reno.
Fast retransmit/recovery oraz adaptacyjne RTO obsługują stratę. Bufor odbiorczy, rwnd,
okno nadawcze i adaptacyjne RTO są wdrożone. Model aplikacji pozostaje poza
zakresem symulatora.
Limit dostępu jest maksymalną zdolnością łącza, nie wymuszonym tempem nadawcy;
ACK/RTT i przerwy już ograniczają jego faktyczny ruch. Strata nie daje zdalnemu
nadawcy natychmiastowej informacji. Wynik przeciążenia opisuje ten uproszczony
transport, bez gwarancji realizmu TCP lub fairness Linuxa. Prosty model CPU
jest wdrożony; politykę TX per przepływ i dalszy TCP rozwijamy później;
szczegółowy RSS/NAPI pozostaje dalszym, opcjonalnym rozszerzeniem.

**Kontrakt widoku i raportów:**

- `topology.ingress` zawiera wspólną konfigurację i statystyki oraz dwa wpisy
  `queues` ze stroną, pojemnością i własnymi licznikami. Jest zachowany raz
  przy grupowaniu, filtrowaniu i ograniczaniu liczby elementów grafu.
- Strzałki endpoint → LB pokazują własny dostęp; ich dostarczenie oznacza
  dotarcie do FIFO wejścia, a nie wykonanie handlera. Wspólny RX raportujemy
  osobno, bez kopiowania jego liczników do każdej strzałki.
- Widok ustawia klientów po lewej, LB w środku, backendy po prawej. LB ma
  osobne porty RX/TX na obu stronach, dwie zajętości FIFO i wspólne limity.
  Nieznane rodzaje węzłów lub bardziej złożony graf używają układu ogólnego.
- Raport headless ma zbiorczy `Ingress`, dwa `IngressQueues` i listę `Links`
  wyłącznie dla połączeń endpointów. Koniec zachowuje zamrożone bufory i
  transmisje; Stop porzuca cały model.

#### 1.8.2. Wspólny budżet LB i obsługa wyjść

**Uzgodniona semantyka:** jeden budżet forwardingu brutto obejmuje łącznie
wszystkie wyjścia `LB → backend` i `LB → klient`. Budżet działa w Egress
niezależnie od fizycznego wejścia i jego dwóch FIFO z sekcji 1.8.1.

- Pakiet obciąża budżet raz, przy rozpoczęciu transmisji z LB. Nie naliczamy
  go ponownie za wcześniejsze wejście do LB.
- Używamy rozmiaru pakietu wraz z modelowanymi nagłówkami, obecnie `WireSize()`.
  Limit obejmuje również SYN, ACK, FIN i retransmisje. Osobno liczymy payload.
- Odrzucenie przed rozpoczęciem transmisji nie zużywa budżetu forwardingu.
  Strata po rozpoczęciu transmisji zużywa budżet, nawet jeśli pakiet nie dotrze.
- Limit gałęzi i budżet LB obowiązują jednocześnie. Niezależne ustawienie
  `min(limit LB, limit gałęzi)` na każdej gałęzi nie ograniczyłoby ich sumy.
- Budżet jest abstrakcyjną pojemnością przekazywania pakietów. Nie stanowi
  modelu kosztu CPU ani uniwersalnego opisu fizycznego interfejsu full duplex.
- Limit fizycznego wejścia i budżet forwardingu mają oddzielną konfigurację.
  Przejście przez wejście zużywa przepustowość tego łącza, ale nie nalicza
  ponownie budżetu Egress; ten nadal obciążamy raz przy starcie wyjścia.

**Własność i gotowość zasobów:**

- Kolejki wyjściowe LB należą do komponentu obsługi wyjść. Docelowe łącze nie
  przechowuje drugiej ukrytej kolejki tego samego backlogu.
- Start wymaga jednocześnie przydziału wspólnego budżetu i gotowego łącza.
  Wolne wyjście rozpoczyna transmisję; zajęte czeka, nie blokując innych.
- Łącze udostępnia gotowość i informację o jej zmianie. Nie wystarczy wstawić
  pacera przed obecne `Transmit()`, jeśli metoda ukrycie zakolejkuje pakiet
  i później uruchomi go poza kontrolą wspólnego zasobu.
- Przyjęcie do lokalnego bufora nie oznacza dostarczenia. Informacja o odległym
  dropie nie wraca natychmiast do transportu nadawcy.

**Wdrożony szczegół realizacji — pacer pakietowy:** przy przydziale w chwili
`t` atomowo rezerwujemy gotowe łącze i wyznaczamy moment następnego przydziału.

```text
następny przydział LB = t + ceil(rozmiar w bitach / przepustowość LB)
koniec transmisji łącza = t + ceil(rozmiar w bitach / przepustowość łącza)
dostarczenie = koniec transmisji łącza + packetTravelTime
```

Czasy liczymy w całkowitych jednostkach engine. Przydział LB i serializacja
łącza biegną współbieżnie. Nie dodajemy ich jako dwóch szeregowych transmisji
tego samego pakietu ani nie tworzymy fikcyjnego hopu z dodatkową podróżą.
Pacer ogranicza tempo z dokładnością do pakietu; nie obiecujemy idealnego
ciągłego limitu w każdym dowolnie krótkim przedziale czasu.

Zdarzenie nadejścia, zwolnienia łącza lub dostępności budżetu uruchamia próbę
obsługi. Nie skanujemy okresowo wszystkich klientów, nie wykonujemy pustych
ticków i nie dodajemy gorutyny na łącze. Wdrożone `readyOutputs` przechowuje
gotowe głowy FIFO, a pacer utrzymuje co najwyżej jedno potrzebne budzenie.

Limity per gałąź i ochrona całkowitego rozmiaru eksperymentu mają odrębne
znaczenie. Przekroczenie ochronnego limitu zasobów procesu nie powinno udawać
modelowanej straty sieciowej; musi mieć jawny wynik uruchomienia.

#### 1.8.2a. Jawne profile interfejsów LB — implemented 2026-12-05

`interface-profile shared` is the omitted/default baseline: one shared RX
receiver and one global TX scheduling domain. `separate` adds independent
client/backend RX/TX resources. Profile and forwarding mode are fixed for the
run; interface rates and waiting capacities may change atomically on the timeline.

RX inherits that state's ingress settings, with per-interface rate/queue
overrides. TX inherits network-default rate, capacity and AQM, with no added
travel, loss, duplication or bandwidth process. The selected qdisc chooses a
packet before shared physical NIC serialization; completion hands it to a
reserved endpoint access serializer. These are explicit separate stages.
The abstract forwarding grant is charged once at NIC start, with no extra CPU job.

The existing flow queues supply each NIC's aggregate buffer; output capacities
are branch quotas over the same waiting packets. Aggregate AQM uses aggregate
occupancy or original virtual queue wait, then branch AQM if no signal was
selected. Hard overflow wins first. Interface counters own each queue drop;
branch/global views mirror it, and network totals do not add those mirrors again.

FIFO/DRR/WFQ runs per interface under `separate`. At most two eligible interfaces
alternate opportunities for the shared grant. WFQ reference clocks use their
own NIC TX rates, independently of global-grant availability. NIC wakeups retain
ready heaps and DRR cached head counts; they do not reinsert every client output.
Active serialization keeps its captured duration after rate edits, and capacity
shrinks affect new admissions. DSR/tunnel TCP returns bypass the LB interfaces;
health/report traffic still uses the backend NIC and LB resources.

Live/Planned/Results inspectors, native reports and manifests expose the selected
profile and effective resources. No physical junction is added to the DTO.
Drivers, RSS/NAPI, interrupts and offloads remain outside this serialized model.
See [configuration, resource ownership and limits](../visualizer/docs/language/shared-lb-limits.md#interface-profiles).

A change in sharing may affect bottlenecks and LB decisions; this remains a
hypothesis. A comparison must record total/directional rates and buffer budgets:
two 1 Gbit/s interfaces do not provide the same resources as one shared 1 Gbit/s
receiver. Scientific ns-3/Linux/IPVS comparison is deferred to stage 10.

#### 1.8.3. Uproszczony model hosta i polityki TX

**Zawężenie zakresu — 2026-10-25.** Modelujemy ograniczenia zasobów hosta
przez skończoną kolejkę i koszt obsługi pakietów, bez odtwarzania kolejnych
kroków stosu Linuxa. Profil ma być dostępny osobno dla LB oraz każdego backendu;
można współdzielić nazwane profile i nadpisywać parametry poszczególnych hostów.
Szczegółowy RSS/NAPI nie jest warunkiem rozbudowy TCP ani kontraktu adapterów.

Model wdrożono lokalnie 2026-11-05 po mechanizmach TCP z commitów 6–19
i niezależnym lifecycle; nie czekał na BBR (35). Zakres 20 wprowadził zasób hosta,
21 podłączył go do LB, a 22 do backendów. Parametry eksperymentalne i profil
zerowego kosztu można wdrożyć przed pomiarami zewnętrznymi, jawnie oznaczając
je jako założenia. Kalibracja konkretnego systemu jest późniejszym commitem 44;
nie przedstawiamy niezmierzonych parametrów jako profilu prawdziwego procesora.

**Wdrożenie 20–22 — `host-cpu-v1`:**

- Pakiet `host` zawiera wspólny model FIFO i puli rdzeni. Nie zna pakietów TCP,
  klientów ani routingu; wykonuje callback po zakończeniu wirtualnej pracy.
- Konfiguracja `resources.loadBalancer.host` i `resources.backends[].host`
  zawiera `cores`, `packetProcessingTimeNanoseconds` i `queueCapacity`.
  Domyślnie: 1 rdzeń, koszt 0, 1024 miejsca oczekujących. Pojemność nie obejmuje
  pakietów już przetwarzanych. Koszt 0 wykonuje handler od razu, bez zdarzeń CPU
  i bez odrzucania przez CPU. Pojemność 0 pozwala tylko na wolne rdzenie.
- Oba kierunki ruchu LB współdzielą jego pulę CPU. Backend ma własną pulę;
  przetwarza przychodzące SYN, dane, FIN i pozostałe pakiety przed endpointem TCP.
  Wysłanie ACK jest skutkiem tej obsługi; nie naliczamy osobnego kosztu TX.
  Klienci, timery transportu i obecne abstrakcyjne health checks nie mają tego
  kosztu. Sieciowe health checks wraz z zasobami pozostają zakresem 25.
- Pełne FIFO hosta odrzuca nowy pakiet; TCP dowiaduje się o stracie przez ACK
  lub timeout. Nie ma dodatkowego sygnału backpressure ani ECN z kolejki CPU.
  Oznaczanie ECN nadal dotyczy skonfigurowanych kolejek sieciowych.
- Wyłączenie backendu odrzuca lokalną oczekującą pracę CPU; zakończenie symulacji
  anuluje jej zdarzenia. Opóźniony callback sprawdza tożsamość klienta/mapowania,
  aby stara praca nie dotknęła nowego połączenia używającego tego samego klucza.
- Raport i topologia pokazują rdzenie zajęte, długość i szczyt FIFO, odrzucenia,
  czas oczekiwania oraz średnie wykorzystanie od początku czasu wirtualnego:
  zajęty czas rdzeni / (liczba rdzeni × czas obserwacji). To nie CPU procesu Go.
  Usunięto poprzedni licznik pakietów udający CPU i jego cykliczne zdarzenia.
- Frontend pozwala edytować LB, wszystkie backendy wspólnie albo konkretny
  backend. Wartość czasu jest w µs; 0 wyłącza model. Dodano sześć presetów CPU,
  z NewReno/SACK do obserwacji trwałego obciążenia, i odpowiadające im pliki JSON.
- Wykonano code review, poprawki jakości, końcowe review, pełne testy Go/vet,
  150 testów frontendu, lint/build oraz sprawdzenie presetów w przeglądarce.
  Pomiary 7 wariantów × 3 powtórzenia z osobną rozgrzewką opisuje
  `perf-results.md`, sekcja „Follow-up: 2026-11-05, scopes 20–22 host CPU”.
  Profile 10 µs są założonym kosztem do analizy wrażliwości; kalibracja w 44.

Minimalna ścieżka w LB:

```mermaid
flowchart LR
    arrival["Pakiet dostarczony przez wspólne wejście fizyczne"] --> rx["Skończona kolejka hosta"]
    rx --> cpu["Wirtualny zasób CPU<br/>czas obsługi pakietu"]
    cpu --> forwarding["Nowe połączenie: wybór backendu<br/>Istniejące: odczyt przypisania"]
    forwarding --> tx["FIFO wyjść<br/>później polityka per przepływ"]
    tx --> scheduling["Wspólny budżet LB"]
    scheduling --> link["Gotowe docelowe łącze"]
```

**Minimalne parametry i zachowanie hosta:**

- Liczba wirtualnych rdzeni/zasobów obsługi, koszt przetworzenia jednego pakietu
  w jednostkach czasu CPU oraz pojemność kolejki oczekujących pakietów.
- Opcjonalnie osobny dodatkowy koszt utworzenia nowego połączenia, jeśli dane
  pomiarowe uzasadniają rozdzielenie go od zwykłej obsługi istniejącego przepływu.
- Najprostszy wariant ma jedno FIFO i pulę zasobów CPU. Pakiet czeka na wolny
  zasób; jego zajęcie i zakończenie pracy są modelowane w czasie wirtualnym.
  Pełna kolejka powoduje jawny drop na hoście, odrębny od straty na łączu.
- Wiele modelowanych rdzeni może pracować jednocześnie mimo sekwencyjnej
  pętli engine. Są zasobami modelu, a nie gorutynami przetwarzającymi ruch.
- Samo niezależne opóźnienie każdego pakietu nie ogranicza mocy CPU: bez
  zajmowania rdzenia dowolnie wiele pakietów mogłoby być obsługiwanych naraz.
  Przykład założonego profilu: dwa rdzenie i 100 µs obsługi pakietu dają limit
  20 tys. pakietów/s przed uwzględnieniem pozostałych ograniczeń.
- Kolejka hosta zaczyna się po dostarczeniu pakietu z sieci. Jest odrębnym
  zasobem od dwóch FIFO przed wspólnym fizycznym wejściem oraz od kolejek TX.
- Dla LB koszt opisuje jedną ustaloną jednostkę pracy, np. odbiór, odczyt
  przypisania i przekazanie do TX. Kosztu tej samej pracy nie naliczamy drugi raz.
  Dla backendu modelujemy obsługę endpointu TCP, bez modelu aplikacji.
- Czas obsługi CPU, oczekiwanie w kolejce, serializacja i podróż pakietu są
  osobnymi składnikami. Sama zmierzona latencja pakietu nie jest kosztem CPU.
- Koszt backendowego transportu wymaga własnych pomiarów; nie kopiujemy do
  niego automatycznie kosztu forwardingu IPVS ani nie zakładamy, że jest większy.
- Zachować osobny profil idealizowany z zerowym kosztem jako punkt odniesienia.
  Parametry przyjęte do analizy wrażliwości oznaczać jako założone; profil
  konkretnego sprzętu/systemu wymaga kalibracji i walidacji z sekcji 1.15.

**Odłożony szczegółowy profil hosta:** RSS, hashowanie 5-tuple do kolejek RX,
przypisanie kolejek do rdzeni i porcje obsługi inspirowane NAPI rozważyć dopiero
dla konkretnego pytania badawczego i dostępnych danych. Nie próbujemy teraz
odtwarzać przerwań, sterowników ani całego stosu kernela. Idealna pula rdzeni
również jest uproszczeniem; jej skalowanie sprawdzamy pomiarami.

**Implemented TX policies — 2026-12-05:**

- FIFO is the default: one FIFO per output, oldest eligible head first.
- DRR uses a TCP tuple plus direction as a flow key, a fixed 1500-byte quantum
  and separate directional credit. Keyless traffic has one class per directed
  output. Busy branches freeze credit; empty flows release it.
- WFQ uses the same flow identity and capacities, equal TX weights fixed at 1,
  virtual reference service and deterministic admission-sequence ties.
  It promises finish-label order among eligible flow heads, not an ideal GPS
  bound across independently blocked physical outputs.
- Shared resources use one global scheduling domain. Separate resources use
  one qdisc per physical TX interface, with round-robin opportunities for the
  single global grant. WFQ references use global rate in shared and NIC TX
  rate in separate. Neither profile promises equal end-to-end throughput.
- Flow queues share output capacities; separate NICs also impose aggregate
  interface capacity over the same storage. Queue drops spend no grant or
  actual DRR/WFQ service. CPU, TCP connection backlog and packet buffers remain
  different resources.
- Unequal TX weights, client priorities and full FQ-CoDel are not implemented.
  The fixed sojourn AQM is not CoDel, and combining it with DRR does not make
  FQ-CoDel. See [policy examples and comparison](../visualizer/docs/language/tx-scheduling.md).

**Granica z transportem:** istniejące `SetSender(Packet)` oraz
`HandlePacket(Packet)` mogą pozostać fasadą. Warstwę hosta wstawiamy pomiędzy
nie a łącze. Dostarczenie z łącza oznacza nadejście do hosta. Dopiero zakończenie
obsługi przez zasób CPU doprowadza do forwardingu albo zmiany stanu transportu.

Backend transportowy potwierdza odebrane dane. Jawną regułę zwalniania bufora
odbiorczego określa profil odbiornika, bez modelu aplikacji. Koszt obsługi pakietu
backendu nie jest z definicji większy od kosztu LB; wynika z parametrów profilu
hosta. Powrotny ACK przechodzi analogiczną ścieżkę przez LB.

Host stanowi przybliżony profil systemu. Globalny budżet obu kierunków i nasza
polityka TX są jawnymi założeniami, nie domyślnym zachowaniem każdego IPVS/Linux.
Porównanie z rzeczywistym systemem wymaga określenia interfejsów, kolejek,
qdisc, kosztów i trybu forwardingu. Sprzężenie z congestion control opisuje 1.6.

#### 1.8.4. Kontrakt scenariusza, konfiguracja i import

Scenariusz wejściowy, snapshot/topologia oraz przyszły wspólny kontrakt
control plane są oddzielnymi reprezentacjami o różnych odpowiedzialnościach.

Wersjonowany dokument scenariusza opisuje:

- eksperyment: koniec wirtualny, seed, limit zdarzeń, próbkowanie i tempo wykonania;
- klientów/grupy: stabilne identyfikatory, momenty startu i profile obciążenia;
- profile łączy i nadpisania parametrów obu kierunków klienta lub backendu;
- balancer: fizyczny ingress i dwa FIFO wejścia, niezależny budżet Egress, kolejki
  wyjściowe i algorytm wyboru backendu;
- backendy: identyfikatory, parametry sieciowe, zasoby hosta
  i ustawienia endpointu transportowego;
- profil TCP i parametry hostów, z jawną wersją modelu i aktywnymi mechanizmami;
  współdzielone nazwane profile hostów pozostają rozszerzeniem.

**Reguły konfiguracji:**

Wdrożone `resources.loadBalancer.ingress` konfiguruje wspólny odbiornik:
przepustowość, czas podróży, pojemność każdego z dwóch FIFO i loss.
Początkowe defaults: 1 Gbit/s, 0 ns dodatkowej podróży, 1024 miejsca na każde
FIFO i loss 0. Dwa bufory nie otrzymują osobnych limitów przepustowości.
Nie kopiujemy automatycznie przepustowości klientów ani budżetu Egress do tego
zasobu. UI i CLI mają niezależne ustawienia ingress oraz forwardingu.
Defaults są wdrożone w `scenario.DefaultIngressConfig()`; wszystkie cztery
parametry można ustawić w obecnym CLI oraz edytorze JSON. Pełny dokument scenariusza
jest obsługiwany przez HTTP, wraz z profilami, grupami i nadpisaniami.

1. Efektywny parametr powstaje według kolejności: defaults → profil → nadpisanie.
   Brak pola i jawne zero mają inne znaczenie; np. pojemność kolejki zero jest
   poprawną konfiguracją, nie poleceniem przywrócenia wartości domyślnej.
2. Grupa 100 klientów z łączem 100 Mbit/s tworzy 100 niezależnych łączy po
   100 Mbit/s. To nie wspólne 100 Mbit/s dla całej grupy. Nie trzeba rozpisywać
   każdego klienta w JSON; indywidualne wyjątki mogą nadpisywać profil grupy.
3. Backend sprawdza wersję formatu, unikalność ID, referencje profili, jednostki,
   zakresy i rozmiar scenariusza przed utworzeniem modelu. Duże liczby muszą być
   bezstratnie reprezentowalne w uzgodnionym formacie Go/JavaScript.
4. Jedna normalizacja służy UI, importowi, eksportowi, Start i uruchomieniu CLI.
   Frontend otrzymuje wartości domyślne z backendu. Eksport zachowuje potrzebne
   wartości/profil, aby przyszła zmiana defaults nie zmieniała scenariusza.
5. Stabilne ID określają topologię i źródła RNG zasobów. Losowość strat nie
   zależy od liczby odczytów metryk ani przypadkowej kolejności map. Odtworzenie
   wymaga wersji modelu, scenariusza, seedu i czasów/kolejności komend runtime.
6. Runtime spawn wybiera jawny profil/grupę, zamiast po cichu używać jednej
   globalnej konfiguracji dla nowego klienta i jego łączy.

**Przebieg importu i Start:**

```text
edytor JSON, plik lub preset → walidacja/normalizacja → zastosowany draft
    → podgląd efektywnej konfiguracji/topologii → Start
```

Edytor JSON, import i presety pracują na jednym pełnym dokumencie. Apply JSON
sprawdza cały dokument lokalnie i na backendzie, a Discard JSON edits przywraca
zastosowany draft. Błędny tekst lub plik nie niszczy ostatniego
poprawnego draftu, a import nie uruchamia ani nie zmienia działającego modelu.
UI odróżnia draft od konfiguracji aktywnego eksperymentu. Nieaktualna odpowiedź
walidacji nie może nadpisać późniejszych zmian użytkownika.

Proponowany transport dużego dokumentu to HTTP validate i HTTP start, oba
korzystające z tej samej normalizacji. Obecny WS ma limit komendy 64 KiB;
pozostaje do małych komend runtime i snapshotów. Start korzysta z istniejącego
mechanizmu dopuszczenia uruchomienia i właściciela symulacji. Handler HTTP nie
tworzy ani nie mutuje modeli poza właścicielem; czas życia requestu nie staje
się czasem życia całego uruchomienia.

#### 1.8.5. Topologia, telemetria i lifecycle nowego wariantu

- Graf i statystyki powstają z rzeczywiście utworzonych łączy i zasobów.
  Każde łącze pokazuje własną konfigurację, kolejkę i straty. Budżet LB oraz
  jego kolejki są zasobami węzła; nie rysujemy budżetu jako fikcyjnego hopu.
- Graf pokazuje klientów po lewej, LB w środku i backendy po prawej.
  Dwa FIFO wejścia i jeden fizyczny odbiornik są zasobami LB, opisanymi raz
  przez `topology.ingress`. Nie dodajemy węzła agregatora ani podpisu kernel RX.
  Limity poszczególnych dostępów i limit wspólnego odbiornika są prezentowane
  oddzielnie. Wyjścia do obu stron zachowują FIFO per cel i wspólny Egress.
- Agregacja wielu klientów musi być opisana jako grupa niezależnych łączy,
  np. „100 × 100 Mbit/s”. Nie przedstawia ich jako jednego wspólnego kabla.
- Duży graf pozostaje filtrowany/agregowany. Zachowujemy stabilne ID i layout
  między snapshotami; przyszłe typy hostów/kolejek nie wymagają przebudowy
  całego interfejsu wizualizacji.
- Pełna konfiguracja i topologia strukturalna nie muszą być ponawiane co
  próbkę. Proponujemy referencję konfiguracji/uruchomienia i kompaktowe dane
  bieżące, z możliwością pobrania pełnej konfiguracji po ponownym połączeniu.
- Przy v2 zmiana publikowanego parametru także unieważnia definicję topologii,
  nawet gdy ID i liczba zasobów pozostają te same. Dotyczy to m.in. bitrate,
  kolejek, ingress/Egress i CPU. Po pełnym atomowym przejściu publikujemy nową
  rewizję definicji przed metrykami, które się do niej odwołują; Results zachowuje
  powiązanie próbki z właściwą konfiguracją. Nie wystarczy wykrywanie zmian składu.
- Osobno mierzymy tempo przydziałów/brutto LB, bajty na poszczególnych łączach,
  faktycznie dostarczone bajty i goodput unikalnego payloadu transportowego.
  Nagłówki i retransmisje obciążają sieć, ale nie zwiększają goodputu.
- Limit skonfigurowany i szybkość zmierzona mają osobne pola. Pomiar określa
  okno czasu wirtualnego. Czas podróży sprawia, że tempo dostarczeń może różnić
  się chwilowo od tempa rozpoczętych transmisji.
  Wdrożone `TopologyNode.traffic` podaje TX/RX w B/s i `sampleWindowSeconds`.
  TX pochodzi z ukończonej serializacji (`network.Stats.TransmittedBytes`), RX
  z dostarczonych bajtów; obejmują nagłówki, ACK i retransmisje. Drop kolejki
  nie zużywa TX, a strata po transmisji nadal go zużywa. RX LB bierze wyłącznie
  wspólny ingress, TX sumuje wyjścia; grupy sumują tylko reprezentowanych klientów.
  Próbkujemy po pełnym kroku silnika, domyślnie co 100 ms, także na końcowym
  niepełnym oknie. Cache jest wspólny dla wszystkich węzłów i niezależny od WS
  oraz odczytów topologii. Przy t=0 pomiar jest nieznany, po zakończeniu zamrożony.
  Publikacja przeniesiona po `RunUntil`; nie tworzy własnych zdarzeń engine,
  więc ich licznik nie obejmuje już dawnych callbacków snapshotów. Przy błędzie
  ostatnie okno opisuje faktycznie wykonaną część pracy do aktualnego Now.
- Kolejki raportują długość, czas oczekiwania i odrzucenia według miejsca oraz
  przyczyny. Model hosta dodaje FIFO CPU i zajętość modelowanych rdzeni;
  szczegółowy RX i TX per przepływ pozostają planem. Nie pokazujemy licznika
  pakietów jako zmierzonego CPU Linuxa.
- Już w prostym wariancie rozróżniamy dopływ do wspólnego ingress, oba jego FIFO,
  odrzucenia przed LB i dostarczenia do handlerów od kolejek/dropów Egress.
  Przekroczenie czasu eksperymentu i limit retry nie udają dropu na łączu.
- UI opisuje aktualny profil: rwnd, cwnd Reno, fast recovery i adaptacyjne timeouty;
  kernelowy RX pozostaje planem. Limit skonfigurowany nie jest aktualnym tempem
  nadawcy; liczba dropów nie stanowi jeszcze predykcji realnego TCP.
- Telemetria służy UI/control plane. TCP nie dostaje z niej natychmiastowej
  informacji o odległych kolejkach, stratach ani „należnej” przepustowości.
- Start tworzy model dopiero ze sprawdzonego scenariusza. Stop anuluje cały
  przebieg: engine, łącza, kolejki, zasoby, endpointy i timery. Draft może zostać
  do kolejnego Start; stare komendy/zdarzenia nie przechodzą do nowego modelu.
- Naturalne osiągnięcie końca czasu zachowuje końcowy snapshot z nieukończoną
  pracą. Błąd, np. przekroczenie limitu zdarzeń, także może zachować częściowy
  wynik, ale nie oznacza poprawnego zakończenia dla Results. Stop czyści model.
- Pozostaje jedna globalna symulacja. Niezależne sesje są osobną odłożoną
  rozbudową, opisaną na końcu dokumentu.

**Wdrożony preset do pomiaru wydajności symulatora:** `Simulator throughput`.
Ma 50 klientów i 5 backendów. Dwukierunkowe limity klientów wynoszą 10 TB/s,
backendów 100 TB/s, a wspólny ingress i forwarding LB po 1 PB/s. Są to dziesiętne
bajty/s; w scenariuszu zapisujemy odpowiednio 8e13, 8e14 i 8e15 bit/s. Czas
podróży, przerwy generatora i losowe straty są zerowe, kolejki mają 4096 miejsc.
Przebieg wykonuje 5 ms wirtualnych przy speed 0, próbkuje co 50 µs i ma limit
50 mln zdarzeń. Każdy klient ma 1 GiB danych, więc koniec wynika z czasu,
a nie z wyczerpania strumieni. Cztery presety topologii nadal mają 180 s i speed 1.

Karta `Simulation performance` pokazuje osobno pakiety LB i zdarzenia DES na
sekundę rzeczywistą, łączną pracę oraz czas wykonania. Są to średnie od utworzenia
modelu przez wykonanie runnera, z setupem, próbkowaniem i oczekiwaniem na pacing.
Końcowy druk raportu i ostatnia ramka są poza zamrożonym czasem. Liczymy pakiet
raz przy rozpoczęciu wyjścia z LB, również ACK/retry/control. Po zakończeniu
lub błędzie wynik jest zamrożony, Stop go usuwa. Pomiar opisuje wydajność tego
scenariusza w obecnym symulatorze, nie zamodelowaną moc CPU balancera ani Linuxa.

Tak wysokie bitrate'y sprowadzają czas serializacji ACK i segmentów danych do
minimum 1 ns. Nie są dosłownym brakiem ograniczeń: pozostaje granulacja DES.
W rzeczywistym przebiegu preset wykonał 32 500 138 zdarzeń i 4 999 999 przekazań
LB bez strat i dropów. Wydajność zależy od maszyny, obciążenia i snapshotów;
porównania wymagają tego samego scenariusza i warunków wykonania.

#### 1.8.6. Kontrakt fixed/states i podgląd topologii na osi czasu

**Format uzgodniony — 2026-11-08.** Typy i warstwa odczytu E1.1 są wdrożone lokalnie;
walidacja całej osi czasu i wykonanie pozostają kolejnymi etapami. Publiczny dokument
v2 zawiera `fixed` i `states`; mapa pełnych konfiguracji zastępuje wcześniejszy
pomysł listy publicznych operacji `events`. Wewnętrzny plan przejść nadal
korzysta ze zdarzeń DES. Szczegółową kolejność realizacji określają commity
E1.1–E1.16 w rozpisce epików; wygodniejsza edycja należy do E2, Results do E3,
a język konfiguracji do E4. Osobny panel chaosu pozostaje dalszym rozszerzeniem.

`fixed` zawiera ustawienia wykonania, konfigurację TCP, ID LB, stałe defaults
i profile łączy w `network` oraz domyślne parametry transferów w `workload.defaults`.
Kontrakt E1.1 zachowuje istniejące profile sieciowe; nie dodaje osobnego mechanizmu
profili transferów ani referencji do nich. `states` jest mapą:

```text
states
  "0"           → {resources, workload}
  "30000000000" → {resources, workload}
  "60000000000" → {resources, workload}
```

Klucze są kanonicznymi, nieujemnymi liczbami całkowitymi nanosekund zapisanymi
jako tekst; wymagamy `0`. Kolejność pól JSON nie ma znaczenia: sortowanie jest
numeryczne i bezstratne. Walidator odrzuca duplikaty w surowym JSON, niepoprawne
klucze i chwile spoza uzgodnionego zakresu czasu. Pierwszy wariant używa
`0 <= t < duration`; stan zaczynający się dokładnie na końcu nie ma czasu działania.

Każda wartość jest pełną konfiguracją obowiązującą od tego czasu do następnego
stanu albo końca eksperymentu. Nie dziedziczy poprzedniego stanu. Opcjonalne
ustawienia rozwiązujemy z `fixed`/wybranego profilu i jawnych defaults modelu.
`resources` opisuje ustawienia LB i zbiór backendów; `workload` opisuje generatory
klientów, ich budżety i parametry przyjść/strumieni, a nie zrzut aktywnych TCP.

**Walidacja i przygotowanie przed Start:** frontend sprawdza cały dokument;
backend niezależnie normalizuje i waliduje cały harmonogram oraz wylicza różnice
między kolejnymi stanami przed utworzeniem działającego świata. Silnik wykonuje
gotowe przejścia; nie waliduje ponownie dokumentu podczas symulacji.
Wspólne przykłady poprawnych i błędnych dokumentów sprawdzają zgodność reguł
obu stron. Błąd późniejszego stanu blokuje cały eksperyment.

**Komendy podczas przebiegu v2:** ręczne `SetAlgorithm` i `SpawnClient`
są odrzucane przez backend i niedostępne w UI. Algorytm oraz napływ klientów
wynikają z wcześniej zwalidowanych `states`; przygotowane różnice nie mogą
zostać unieważnione przez niezanotowaną mutację runtime. Start/Stop zachowują
swoją rolę, a Stop identyfikuje cel i komendę zgodnie z P0. Ewentualne późniejsze
przywrócenie ręcznych mutacji wymaga jawnych zasad pierwszeństwa, budżetowania
i dziennika zaakceptowanych działań z czasem/kolejnością dla odtworzenia wyniku.

Sprawdzamy m.in. zakresy wartości, referencje, unikalność ID, limity klientów
i dopuszczalne zmiany pól. Dla tego samego backendu zachowujemy ID, adres i port.
Nowe ID oznacza nowy obiekt, brak poprzedniego ID oznacza usunięcie; same migawki
nie pozwalają odróżnić intencji przemianowania od usunięcia i dodania.
Usuniętego ID nie wykorzystujemy ponownie. Nazwa wyświetlana może się zmieniać.
Istniejące grupy zachowują postęp generowania; kolejne wystąpienie nie odtwarza
ich klientów. Zmiany budżetu/tempa nie mogą planować przyjść w przeszłości.
Zakończenie generatora nie zamyka automatycznie już utworzonych połączeń.

**Atomowe wykonanie:** w chwili `t` właściciel DES stosuje całą zmianę przed
innymi zdarzeniami z timestampem `t`. Podczas stosowania nie uruchamiamy obsługi
pakietów ani dispatchu nowych transmisji/zadań CPU z częściowo zmienionej
konfiguracji. Po zatwierdzeniu wznawiamy gotowe zasoby. Samo zastosowanie
domyślnie nie zużywa czasu wirtualnego; koszt rzeczywisty wpływa tylko na czas
wykonania programu. Nie resetujemy świata ani stanu TCP niezmienionych obiektów.
Podmiana wskaźnika konfiguracji nie zastępuje aktualizacji działających zasobów.

Algorytm LB wpływa na nowe przypisania. Cztery timeouty mapowań mogą się zmieniać
od pierwszej wersji: istniejące i przyszłe wpisy używają nowego limitu przy
kolejnym cleanup, zachowując `lastActivity`; wydłużenie nie odtwarza usuniętych
wpisów. Reguły pakietów w toku, zmniejszania kolejek/rdzeni oraz zachowania
generatorów ustalono w [kontrakcie E1.1](../examples/scenarios/CONTRACT.md#timeline-runtime-rules).
Walidacja i wykonawcy mają zachować te reguły; sam czytnik jeszcze ich nie egzekwuje. Dopuszczalne
przeciążenie lub brak backendów nie jest automatycznie błędem walidacji.

**Rozszerzenie epica 1 — 2026-11-08: przeciążenia i nagłe skoki ruchu.**
Konfiguracja czasowa obejmuje zarówno zmiany zasobów, jak i harmonogram
legalnego obciążenia L4. Ten zakres realizuje wymaganie „Symulacja przeciążeń
i nagłych skoków ruchu”; nie odkładamy go do późniejszego bloku SYN flood
i mechanizmów obronnych (37–41).

- Definiujemy fazy: ruch bazowy → nagły wzrost lub krótki burst → powrót
  do bazowego napływu. Możliwe są kolejne fale i dłuższe okresy dużego ruchu.
  Scenariusz określa start, koniec/czas trwania, liczbę lub tempo nowych klientów
  (np. nowe połączenia/s) oraz profil ich transferów: bajty i przerwę nadawcy.
  Punktem wyjścia są istniejące grupy z `Count`, `StartAt` i `ClientGap`.
- Zdarzenia uruchamiają dodatkową grupę, zmieniają tempo przyszłych przyjść
  albo kończą dopływ z danego źródła. Powrót po burście zatrzymuje kolejne
  przyjścia z tego burstu; istniejące połączenia, oczekujące pakiety i retransmisje
  pozostają w modelu i kończą się według TCP. Nie kasujemy ich dla wymuszenia
  natychmiastowego spadku obciążenia.
- Walidacja obejmuje granice faz, nakładające się fale, limity liczby klientów
  i kolejność zdarzeń w tym samym czasie. Powrót parametrów ma jawną regułę,
  aby zakończenie jednej fali nie nadpisało innej trwającej zmiany.
- Przeciążenie jest skutkiem dopływu pracy wobec skończonej przepustowości,
  CPU i kolejek. Można je wywołać większym ruchem lub osobną zmianą zasobów,
  np. zmniejszeniem przepustowości LB. Nie dodajemy flagi wymuszającej dropy.
  Dla przeciążenia CPU profil musi mieć dodatni koszt przetwarzania pakietu.
  Parametry generatora opisują zadane obciążenie; rzeczywisty przepływ nadal
  zależy od TCP, ACK, okien i dostępnych zasobów.
- Dodajemy presety: krótki burst, skok utrzymywany przez ustalony czas,
  kolejne fale oraz przeciążenie sieci albo CPU. Ich parametry muszą faktycznie
  doprowadzać do założonego ograniczenia w przebiegu kontrolnym.
  Obserwujemy tempo ruchu, kolejki, dropy, retransmisje i czas powrotu
  do stabilnej pracy przed skokiem, podczas niego i po jego zakończeniu.
- Podgląd osi czasu pokazuje planowane fazy napływu i limity zasobów.
  Zajętość kolejek, dropy i wpływ na transfery poznajemy dopiero w symulacji.
  Results (1.8.7) po wdrożeniu zachowa odebrane metryki tych faz wraz
  z konfiguracją, umożliwiając późniejszą analizę i eksport.

Wersjonowany dokument `fixed`/`states` pozostaje wspólnym wejściem edycji,
importu/eksportu i Start. Pozwala przygotować zmiany środowiska eksperymentu
bez odłożonego wspólnego control plane. Zaplanowana awaria nie przekazuje
logice balancera automatycznie wiedzy o jej wykryciu.

**Przykładowe operacje:**

- dodać klientów lub grupę klientów w wybranym momencie;
- rozpocząć lub zakończyć fazę zwiększonego napływu klientów albo zmienić
  tempo ich przyszłych przyjść;
- dodać backend i jego łącza albo usunąć go z topologii;
- zabić backend, przywrócić go lub zmienić jego stan administracyjny;
- zmienić przepustowość łącza, wspólny limit LB, pojemność kolejki lub inny
  obsługiwany parametr;
- rozszerzać kontrakt o kolejne jawnie typowane operacje, zamiast tworzyć
  osobne, niespójne mechanizmy dla każdego rodzaju zmiany.

Powyższe operacje wynikają z porównania pełnych stanów, nie z osobnej publicznej
listy poleceń. Kompilator przejść używa stabilnych ID do wskazywania zasobów.
Awaria, drain i usunięcie backendu mają różne znaczenie; wymagają jawnych reguł
konfiguracji i wykonania. Wpływ usunięcia zasobu lub zmiany limitu na istniejące
połączenia, oczekujące pakiety i trwające transmisje określamy przed wykonawcą.

**Czas:** w symulatorze harmonogram używa czasu wirtualnego względem Start.
Dla eksperymentów na prawdziwym LB można później odwzorować ten harmonogram
na czas rzeczywisty od Start; szczegóły mapowania pozostają do ustalenia.
Kontrakt jawnie określa domenę i punkt odniesienia czasu. Nie utożsamiać
czasu zdarzenia z tempem odtwarzania frontendu.

**Podgląd przed Start:** frontend udostępnia slider wyłącznie po timestampach
zadeklarowanych w `states`. Graf pokazuje planowaną konfigurację klientów,
backendów, ich dostępność, łącza oraz obowiązujące w wybranym stanie limity.
Pozycje slidera są indeksami; klucze czasu zachowują dokładne nanosekundy także
powyżej 2^53. Zasoby i skierowane łącza mają inspektory ustawień. Jeden stan daje
slider wyłączony na jedynym timestampie. Edycja harmonogramu odbywa się w JSON;
wybór stanu w podglądzie nie zmienia dokumentu ani nie uruchamia symulacji.

**Zakres podglądu:** ma wyłącznie pokazywać, jak topologia i jej skonfigurowane
parametry zmieniają się według dokumentu scenariusza. Nie przewiduje rozkładu
ruchu między backendami, faktycznej przepustowości, stanu połączeń TCP,
zajętości kolejek ani przyszłych decyzji kontrolera/ML. Te wyniki uzyskujemy
dopiero po uruchomieniu symulacji. Przewijanie podglądu nie wykonuje symulacji
pakietów i nie zmienia stanu aktywnego eksperymentu.
Obserwowane zdrowie backendu pozostaje oddzielone od jego zaplanowanej awarii.
Całe `fixed` i `states` zachowujemy przy imporcie/eksporcie scenariusza.
Format mapy i wykonanie E1 są wdrożone; obecna edycja pełnych stanów odbywa się w JSON.

**Frontendowy chaos config — dopisane 2026-10-25.** Użytkownik nie musi
importować całego scenariusza, aby przygotować eksperyment z zakłóceniami.
Może wybrać bazowy preset lub skonfigurować topologię w edytorze JSON, a następnie
ustawić osobny panel chaosu dla tego samego draftu. Import pełnego dokumentu
pozostaje alternatywną ścieżką, a nie warunkiem użycia chaosu.

Panel pozwala określić cele zakłóceń, rodzaje operacji, moment rozpoczęcia,
czas trwania, powtarzanie i intensywność. Przykłady: wyłączenie i powrót
backendu, okresowe awarie, zmiana limitu przepustowości, dodatkowe opóźnienie
lub straty na wskazanych łączach oraz skok napływu klientów. Dla losowych
harmonogramów potrzebny jest jawny seed; dokładny zakres reguł ustalimy później.

Chaos config stanowi warstwę konfiguracji tego samego scenariusza i rozwija
reguły do wspólnego formatu `states`. Zdefiniować sposób łączenia z ręcznymi
stanami, rozstrzyganie konfliktów i powrotu parametrów po zakończeniu zakłócenia.
Walidacja obejmuje wynik połączenia z bazową topologią. Eksport i zapis
uruchomienia zachowują reguły, seed oraz harmonogram potrzebny do odtworzenia.

Pierwszy wariant może rozwijać reguły do deterministycznych pełnych stanów przed
Start: podgląd i runtime korzystają wtedy z tego samego wygenerowanego dokumentu.
Na osi czasu widać, kiedy zmieni się dostępność backendów, topologia lub limit.
Ewentualne reguły zależne od przyszłego stanu symulacji można pokazywać tylko
jako reguły i zakres działania; ich konkretnych skutków nie przewidujemy.
Reakcję balancera, ruch i wyniki TCP obserwujemy dopiero podczas symulacji.
To zapis przyszłego zakresu, bez implementacji panelu ani nowego formatu teraz.

#### 1.8.7. Results: historia metryk na froncie i eksport

**Zakres historyczny i zmiana w E8 — 2026-11-26:** poniżej pozostaje opis
dotychczasowego archiwum localStorage. Docelowy recorder PostgreSQL z E8
zbiera dane w backendzie i archiwizuje też częściowy wynik kontrolowanego błędu
silnika, z `execution_status = failed` i potwierdzonym statusem zapisu.
To zastępuje poniższe wykluczenie takiego autozapisu w starym Results.
Stop and clear nadal wyklucza zapis wyniku. Manifest planowanych prób serii
jest trwały i niezależny od czyszczenia nieukończonych zapisów runów.

**Uzgodnienie — 2026-11-08, do najbliższego bloku modernizacji.** Obok zakładki
`Topology` dodajemy `Results`. Frontend zbiera metryki podczas odbioru WebSocket,
po zakończeniu podsumowuje je i zapisuje lokalnie. W tym wariancie wyników
ani ich historii nie wysyłamy na backend. To plan, bez implementacji teraz.

**Przepływ danych:**

```text
odebrana i sprawdzona próbka WS → kolekcja bieżącego przebiegu w RAM
    → poprawne zakończenie albo Stop simulation and save to results
    → zamrożony wynik: podsumowanie + odebrane próbki + kontekst eksperymentu
    → repozytorium localStorage → Results → podgląd / eksport JSON lub XLSX
```

**Co zbieramy i jak wyznaczamy podsumowanie:**

- Rejestrujemy każdą poprawną odebraną próbkę, zanim React lub odbiornik
  telemetrii połączy aktualizacje widoku. Kolekcja należy do sesji przebiegu,
  nie do strony `Simulation` albo `Topology`; działa także podczas nawigacji.
- Korzystamy z istniejącego interwału publikacji w rzeczywistych ms. Nie dodajemy
  drugiego timera próbkującego i nie zakładamy idealnie równych odstępów.
  Ramki końcowe lub związane z komendami także mogą zawierać metryki.
- Zachowujemy wartości metryk LB, backendów, klientów/grup, łączy i kolejek,
  które rzeczywiście dotarły do przeglądarki. Nie odtwarzamy brakujących okresów.
  Dane zapisujemy w zwartej strukturze, z definicją topologii osobno dla każdej
  rewizji, zamiast powielać opis zasobów w każdej próbce.
- Wersjonowany wynik zawiera lokalny identyfikator, identyfikację przebiegu,
  powód zakończenia, faktycznie uruchomiony scenariusz i seed, interwał odbioru,
  czas wirtualny próbek, rzeczywisty czas ich odebrania, podsumowanie oraz serię.
  Zamraża także wersję modelu, dane builda i hash konfiguracji z manifestu P0.1,
  aby wyniki tego samego scenariusza z różnych implementacji były rozróżnialne.
  Zachowujemy ID zasobów, jednostki, rewizje i dokładne liczby konfiguracji.
  Nie zapisujemy edytowanego draftu jako konfiguracji zakończonego przebiegu.
- Bezstratność zaczyna się na granicy kontraktu telemetrii, nie dopiero w pliku:
  E3.1 zachowuje duże całkowite liczniki i limity bez zaokrąglenia w backendzie,
  JSON, frontendzie i definicjach HTTP. Przybliżone wartości do wykresów są
  oddzielone od danych źródłowych używanych w archiwum i eksporcie.
- Liczniki kumulacyjne bierzemy z odpowiedniego stanu końcowego albo przyrostu;
  nie sumujemy ich ponownie po wszystkich ramkach. Tempo transferu odnosimy
  do czasu wirtualnego, a wydajność wykonania silnika do czasu rzeczywistego.
  Wykorzystanie CPU jest średnią od utworzenia modelowanego hosta, niezależną
  od chwili rozpoczęcia obserwacji przez frontend.
- Widok szczegółów może pokazywać wykresy otrzymanych serii, np. throughput,
  CPU, kolejki i obecne p95 czasu życia połączeń. Nowe p95/p99 transferów wymagają
  właściwych danych transportu; nie wyliczamy ich ze średnich ani z próbek p95.
  Ich pomiar, kontrakt, wykresy oraz zapis/eksport są jawnym zakresem E8.

**Kiedy zapisujemy wynik:**

- Naturalne `finished` bez błędu wykonania zapisuje wynik raz po otrzymaniu
  niezastępowalnej wiadomości zakończenia P0.4 i dołączeniu końcowej próbki.
  Sam zwykły snapshot WS nie jest jedynym nośnikiem zakończenia.
  Poprawne zakończenie silnika może obejmować nieudane lub
  nieukończone transfery; nie wymagamy sukcesu każdego klienta.
- Osobny przycisk `Stop simulation and save to results` zatrzymuje przebieg
  i zapisuje zebrane dane jako wynik przerwany przez użytkownika, z jawnym
  zakresem obserwacji. Zwykłe `Stop and clear`, reset, błąd silnika lub utrata
  WebSocket nie powodują automatycznego zapisu wyniku.
- Intencję zwykłego Stop lub Stop z zapisem wiążemy z konkretnym przebiegiem
  przed wysłaniem komendy. Dzięki temu końcowa ramka czekająca w odbiorze nie
  uruchomi przypadkowego autozapisu po zwykłym Stop. Odrzucenie komendy lub
  błąd jej wysłania wycofuje tę intencję, a zbieranie może trwać dalej.
- Dane muszą przetrwać reset bieżącego widoku. Stop z zapisem zachowuje
  ostatnie odebrane ramki tego przebiegu do potwierdzenia zatrzymania,
  a wyzerowany stan `idle` nie zastępuje jego podsumowania.
  Zapisane granice określa ostatnia rzeczywiście dostarczona próbka, nie
  domniemany stan silnika dokładnie w momencie kliknięcia. Obowiązkowy kontrakt
  P0.2–P0.4 wiąże Stop i potwierdzenie z docelowym `runId` oraz `commandId`,
  chroni przed zatrzymaniem nowszego przebiegu i przed zastąpieniem końcowej
  wiadomości przez nowszy snapshot. Samo `idle` nie potwierdza konkretnego Stop.
  Nie wymaga to przesyłania archiwum wyników do serwera.
- Naturalny koniec ścigający się ze Stop z zapisem oraz ponowiona ramka końcowa
  prowadzą do jednego wyniku. Nie deduplikujemy zwykłych próbek wyłącznie po
  czasie wirtualnym: dwie poprawne ramki mogą mieć identyczny timestamp.

**Ciągłość obserwacji i przechowywanie:**

- Lokalny identyfikator wyniku jest niezależny od jednoznacznego `runId` z P0.1.
  P0.3 numeruje publikacje przed ich ewentualnym zastąpieniem w hubie; skoki
  numeracji pozwalają wykryć pominięcia także bez reconnectu. Oznaczamy
  przyłączenie w trakcie przebiegu, przerwy połączenia, pominięte publikacje
  i brak definicji konkretnej rewizji. Nie łączymy przebiegów po restarcie i nie
  uznajemy ciągłego połączenia za dowód pełnej historii. Dwie ramki z tym samym
  czasem wirtualnym mogą być różnymi publikacjami; sam timestamp nie jest ich ID.
- Bieżąca kolekcja pozostaje w RAM. Odświeżenie lub zamknięcie strony przed
  zapisem może ją utracić; nie jest to backendowe rejestrowanie całej symulacji.
- `ResultsRepository` oddziela zapis/odczyt/usuwanie wyniku od kolekcji i widoków.
  Pierwszy adapter używa localStorage; przyszły może używać backendu lub innego
  magazynu. Format wyniku ma własną wersję i pozostaje niezależny od UI.
- localStorage ma małą, współdzieloną dla originu pojemność. MDN podaje do
  5 MiB dla localStorage i błąd `QuotaExceededError` po przekroczeniu limitu:
  [limity Web Storage](https://developer.mozilla.org/en-US/docs/Web/API/Storage_API/Storage_quotas_and_eviction_criteria#web_storage).
  Nie gwarantujemy przechowania nieograniczonej historii w tym magazynie.
- Nie obcinamy ani nie przerzedzamy próbek po cichu. Szacujemy rozmiar zapisu,
  obsługujemy brak miejsca i niedostępny/uszkodzony magazyn. Przy nieudanym zapisie
  kandydat wyniku pozostaje w RAM do ponowienia lub bezpośredniego eksportu;
  UI mówi wyraźnie, że nie zapisano go trwale. Usuwanie istniejących wyników
  jest dostępne użytkownikowi; nie nadpisujemy ich automatycznie bez polityki.
  Budżet pamięci aktywnej kolekcji także trzeba określić przed implementacją.
- Krótki indeks historii i dane poszczególnych wyników przechowujemy osobno,
  z obsługą niekompletnego zapisu. Lista nie musi ładować wszystkich serii naraz.
  Sam zapis po zakończeniu nie gwarantuje, że cała historia zmieści się w pamięci.

**Zakładka Results i eksport:**

- Zakładka jest bezpośrednio obok `Topology`. Pusta historia pokazuje ikonę
  oraz komunikat o braku rezultatów i dwóch sposobach ich zapisania.
- Lista pokazuje datę, nazwę scenariusza, sposób zakończenia, zakres czasu,
  kompletność obserwacji i liczbę próbek. Szczegóły zawierają podsumowanie,
  wykresy dostępnych serii, eksport i usunięcie wyniku. Historia działa również
  bez połączenia z backendem i po ponownym otwarciu frontendu.
- `Export JSON` zapisuje pełny wersjonowany wynik: metadane, scenariusz,
  definicje zasobów, podsumowanie i próbki. Nie mylić tego z istniejącym eksportem
  samej konfiguracji scenariusza. Eksport działa również z niezapisanego kandydata.
- `Export XLSX` tworzy czytelne tabele z jednostkami i stabilnymi identyfikatorami,
  zamiast wkładać zagnieżdżony JSON do jednej komórki. Proponowane arkusze:

| Arkusz | Zawartość |
|---|---|
| `Run` | Identyfikacja, wynik zakończenia, czasy, kompletność obserwacji i jednostki. |
| `Summary` | Końcowe liczniki i podsumowanie metryk eksperymentu oraz zasobów. |
| `Scenario` | Uruchomiona konfiguracja jako ścieżka pola i wartość, wraz z harmonogramem. |
| `Samples` | Numer próbki, czas wirtualny, czas odbioru i metryki zbiorcze. |
| `Nodes` | Numer próbki, rewizja, ID węzła, nazwa metryki, wartość i jednostka. |
| `Backends` | Pola metryk backendów z `servers[]`, w tym p95 czasu życia połączeń, liczniki i obciążenie. |
| `LinksQueues` | Metryki łączy i kolejek, z kierunkiem i ID zasobu. |
| `Clients` | Otrzymane dane połączeń/transferów klientów, z numerem próbki. |
| `Definitions` | ID i opisy zasobów dla zarejestrowanych rewizji topologii. |

Arkusz `Backends` zachowuje również pola, których nie ma w metrykach węzłów
topologii; eksport obejmuje wszystkie odebrane metryki, nie tylko graf.
Brak pomiaru pozostaje brakiem, nie zerem. Eksporter zachowuje dokładne
liczby jako tekst, gdy reprezentacja liczbowa arkusza zmieniłaby ich wartość.
Duże tabele dzielimy na arkusze/pliki według udokumentowanych limitów, bez
ucinania danych. Excel ma limit 1 048 576 wierszy na arkusz i 32 767 znaków
na komórkę: [specyfikacja Microsoft](https://support.microsoft.com/en-us/excel/excel-specifications-and-limits).

**Przyszła persystencja:** kolekcja z frontendu może później wysyłać zamrożony
wynik na backend. Alternatywnie backend będzie akumulował metryki i zapisywał je
przez worker do bazy, synchronicznie lub asynchronicznie. To dwa osobne miejsca
zbierania danych: podmiana repozytorium nie zapewni historii z okresu zamkniętej
przeglądarki. Teraz nie wdrażamy bazy, workera ani wysyłania rezultatów.

**Podział wdrożenia Results:** obowiązują przygotowanie P0 i commity E3.1–E3.9 w rozpisce
najbliższego bloku. Zastępują wcześniejszą roboczą listę R1–R6; opis w tej
sekcji określa zachowanie funkcji, nie drugą kolejność implementacji.

Przy implementacji sprawdzić m.in. szybki run kończący się przed pobraniem
metadanych, serię ramek przed renderem, zwykły Stop z oczekującą ramką `finished`,
Stop z zapisem ścigający się z naturalnym końcem, odrzucony Stop, reconnect,
nawigację, brak miejsca w localStorage, odczyt po odświeżeniu i eksport
z zachowaniem próbek. Nie zapisujemy automatycznie błędu silnika jako sukcesu.
Sprawdzić także opóźniony Stop A po starcie B, zastąpienie końca A zwykłym
snapshotem B, skok numerów publikacji bez rozłączenia oraz duże liczniki,
których wartości nie wolno zaokrąglić przed eksportem.

### 1.9. Balancer, zdrowie i decyzje kontrolera

The model forwards one TCP connection between client and backend; LB does not
terminate two transport legs as a TCP proxy. Fixed NAT mode returns through LB.
DSR and IPIP tunnel modes return TCP directly through backend/client access,
while health/report traffic retains its LB path. NAT exposes computed DNAT and
reverse-VIP wire tuples; DSR/tunnel preserve the inner VIP tuple, and tunnel
adds 20 outer wire bytes. The canonical TCP key remains immutable. SNAT is not
implemented. Future socket-proxy comparisons must account for their different
connection and resource semantics. See [forwarding profiles](../visualizer/docs/language/shared-lb-limits.md#forwarding-modes).

**Algorytmy wyboru backendu — aktualizacja 2026-11-22:**

Wdrożone są wszystkie algorytmy E6.3–E6.12 w `simulator/algorithms`:
`RoundRobin`, `Random`, `WeightedRoundRobin`, `LeastConnections`,
`WeightedLeastConnections`, `PowerOfTwoChoices`, `SourceHashing`, `FlowHashing`,
`ConsistentHashing`, `Maglev`, `ShortestExpectedDelay` i `NeverQueue`.
Normalizacja i JSON/CLI przyjmują odpowiednio `roundRobin`, `random`,
`weightedRoundRobin`, `leastConnections`, `weightedLeastConnections`,
`powerOfTwoChoices`, `sourceHashing`, `flowHashing`, `consistentHashing`, `maglev`,
`shortestExpectedDelay` i `neverQueue`. E6.13 — wspólne porównania — domknięto
2026-11-23 w commicie `0e5d7be`; zapis wyników i odtwarzanie opisano przy E6.13 powyżej;
numery 26–34 identyfikują ukończone zakresy algorytmów.

| Algorytm | Dane i parametry potrzebne do wyboru |
| --- | --- |
| Round Robin — wdrożony | Lista dostępnych backendów i pozycja w cyklu. |
| Random — wdrożony | Lista kandydatów i RNG należący do eksperymentu. |
| WRR — 26; wdrożony E6.3 | Efektywne wagi i kredyty smooth WRR; bez losowania i kwantyzacji wag. |
| LC — 27; wdrożony E6.4 | Liczniki mapowań LB, włącznie z half-open i closing; remis według kolejności kandydatów. |
| WLC — 28; wdrożony E6.5 | Mapowania LB podzielone przez efektywną wagę; remis według kolejności kandydatów. |
| P2C — 29; wdrożony E6.6 | Osobny seedowany RNG, dwóch różnych kandydatów i ich liczniki mapowań LB; remis wygrywa pierwszy wylosowany. |
| Source Hashing — 30; E6.7 wdrożony | Kanoniczne źródłowe IP, FNV-1a64 i stabilna kolejność ID. |
| Flow Hashing — 30; E6.8 wdrożony | Kanoniczne 5-tuple, FNV-1a64 z mieszaniem bitów i stabilne ID. |
| Consistent Hashing — 31; E6.9 wdrożony | 5-tuple, ID, pierścień; `hashVirtualNodes` 1–1024, domyślnie 128. |
| Maglev — 32; E6.10 wdrożony | 5-tuple, ID, prime `maglevTableSize` 17–65537, domyślnie 65537. |
| SED — 33; E6.11 wdrożony | Minimum `(mapowania + 1) / efektywna waga`. |
| NQ — 34; E6.12 wdrożony | Pierwszy dopuszczony backend bez mapowań, inaczej wspólny SED. |

**Zależności implementacji i granice modelu:**

- Wagi są konfiguracją, a liczba połączeń obserwowanym stanem LB. Samo
  stare `Server.Weight` jest metadanymi `Score()`, a nie źródłem nowych wag
  routingu. E6.1.2 (`938a336`) wprowadza `algorithms.Weight` oraz deklarowane
  i efektywne wagi należące do LB. Kolejne podetapy E6.1 udostępnią je
  w scenariuszu, walidacji, UI i raportach. Tryb `manual` nie wyprowadza
  ich automatycznie z CPU ani pasma; odpowiada za to późniejsze `capacity`.
- Ustalamy profil liczników: rezerwacje nowych przypisań, połączenia półotwarte,
  ustanowione i zamykane. Nowy wybór musi od razu uwzględnić rezerwację w stanie
  LB. Oparcie wyboru wyłącznie na `Server.ActiveConnections`, zwiększanym
  dopiero po handshake, ukryłoby już przydzielone połączenia podczas burstu SYN.
  Przy porównaniu z IPVS dopasowujemy reguły konkretnego schedulera.
- Lokalne E6.1.1 przekazuje `SelectionContext.FlowKey` do
  `Algorithm.Pick(context, candidates)` i stabilne ID backendów w kandydatach.
  Nie jest to odłożony wspólny kontrakt dla różnych load balancerów.
  Kodowanie klucza i ID, funkcję hash oraz ewentualny seed określą odpowiednie
  algorytmy haszujące; ten etap nie dodaje haszowania.
- Consistent Hashing i Maglev implementujemy oddzielnie. Zmiana członkostwa
  przebudowuje pierścień lub tablicę dla nowych połączeń. Dla wybranego backendu
  niedopuszczającego ruchu określamy jawny fallback albo błąd; istniejące
  połączenia zachowują swoje mapowania.
- P2C używa osobnego strumienia losowości wyboru backendu. Remisy i przypadek
  jednego kandydata mają deterministyczne reguły. Nie zmieniamy losowań ruchu
  i strat przez dołożenie losowego schedulera.
- SED minimalizuje `(liczba połączeń + 1) / waga wydajności`; to szacunek,
  bez wiedzy o przyszłej długości transferu. NQ najpierw wybiera backend
  bez połączeń, potem stosuje SED. Obecne `Server.Score()` oparte na
  `LatencyP95Milli / Weight` nie stanowi implementacji SED; dotychczasowy
  percentyl życia połączenia nie jest pomiarem RTT ani opóźnienia aplikacji.
- Każdy zakres dodaje wybór algorytmu i jego ustawienia do scenariusza,
  normalizacji, UI i raportu oraz scenariusze sprawdzające przypisania,
  remisy, brak kandydatów i zmiany dostępności. Dla haszowania sprawdzamy
  powtarzalność i zmianę przypisań przy dodaniu lub usunięciu backendu.

Planowane zasady:

- Wybór backendu raz na nowe połączenie TCP.
- Algorytmy z commitów 26–34 oraz wdrożone RR i Random wybierają wyłącznie
  spośród backendów dopuszczających nowy ruch. Brak dostępnego backendu
  ma jawny wynik.
- Zmiana wag, administracyjne wyłączenie i drain blokują nowy ruch zgodnie
  z kontraktem, pozostawiając istniejące przypisania.
- Fizyczna awaria jest osobnym zdarzeniem i wpływa również na już obsługiwany
  ruch; istniejące połączenia nie przenoszą się automatycznie do innego backendu.
- Wygaszenie przepływu zwalnia lokalne mapowania i zasoby danego hosta;
  pozostałe endpointy wykrywają zamknięcie lub awarię niezależnie, zgodnie z 1.12.
- Rzeczywista kondycja backendu, wynik obserwacji health checka i stan
  administracyjny są oddzielnymi pojęciami.

Health checki są zdarzeniami: wysłanie proby → przejście przez model zasobów →
odpowiedź albo timeout → aktualizacja obserwowanego zdrowia. Próby badają
dostępność transportu i mogą korzystać z zasobów hosta; nie sprawdzają logiki
aplikacyjnej. Profil proby musi być określony w scenariuszu.

Control plane E7 dobiera wagi, a scheduler E6 stosuje je przy nowych mapowaniach.
Polityki `static`, `threshold`, `feedback` i `rl` mają wspólne granice obserwacji
i akcji. Domyślny krok działa co konfigurowalny interwał czasu wirtualnego;
okno pomiarowe oraz uczenie parametrów RL są odrębnymi ustawieniami.
Obserwacja kontrolera nie jest snapshotem UI. Liczniki zdarzeń aktualizujemy
na bieżąco, a odczyt na potrzeby decyzji nie wymaga serializacji topologii.
Tryb zegara rzeczywistego jest osobnym eksperymentem zależnym od szybkości
wykonania, z zapisem rzeczywistych wirtualnych chwil odczytu i zastosowania.
Szczegóły harmonogramu, polityk i treningu określa Epic 7 powyżej.

Wewnętrzny kontrakt określi identyfikatory, jednostki, brakujące/stare pomiary,
rewizję konfiguracji, znaczenie wag i potwierdzenie zastosowania. Nieznana
metryka nie może oznaczać zmierzonego zera. Proste polityki E7 mogą działać
w procesie symulacji; dla RL planujemy osobny proces i IPC, z propozycją
odłożenia pełnej integracji opisaną w E7. Wspólny kontrakt i adaptery dla różnych
balancerów pozostają w Future. Zewnętrzny proces wymaga uzgodnionych kroków:
obserwacja → decyzja → zastosowanie → dalsza symulacja. Polling według zegara
ściennego nie zastąpi tych kroków w powtarzalnym eksperymencie przyspieszonym.

### 1.10. Metryki, wizualizacja i koniec eksperymentu

**Zakres wykonawczy — aktualizacja 2026-11-26:** ścieżkę nowych p95/p99 faz
transferu od pomiarów transportu przez PostgreSQL i agregację do końcowych
Results oraz JSON/XLSX realizujemy w E8. Pierwsza wersja udostępnia je po
finalizacji zapisu, bez wyliczania i wykresów tych percentyli w live UI.
Dotychczasowy p95 życia połączeń pozostaje osobną metryką. Opis poniżej
określa semantykę; szczegółowy podział prac jest w epiku.

- Osobno raportujemy czas handshake, RTT, czas dostarczenia i potwierdzenia
  payloadu oraz życia połączenia. Każda miara ma określone zdarzenie początku
  i końca; nie mierzymy czasu odpowiedzi aplikacji.
- p95/p99 mają określone okno czasu wirtualnego i liczbę próbek. Raportujemy
  razem timeouty, odrzucenia, błędy i transfery w toku; same percentyle
  ukończonych transferów mogą ukryć przeciążenie.
- Goodput oznacza unikalne bajty payloadu dostarczone w jednostce czasu.
  Bajty na łączach, liczba pakietów i retransmisje to osobne metryki.
- Wykorzystanie modelowanych zasobów CPU to czas ich zajęcia podzielony przez
  dostępny budżet w oknie. Jest metryką modelu hosta, nie pomiarem CPU programu Go.
- Długości kolejek, liczby połączeń w stanach i powody strat są mierzone osobno.
- Rzeczywisty czas wykonania eksperymentu, pamięć programu i przyspieszenie
  mierzymy zegarem systemowym; nie mieszamy ich z metrykami symulowanego świata.

UI otrzymuje zagregowane, odłączone snapshoty według czasu rzeczywistego,
bez wysyłania każdej operacji pakietowej przez WebSocket.

Aktualizacja 2026-11-04: interwał snapshotów oznacza czas rzeczywisty,
domyślnie 100 ms, niezależnie od `Speed` i czasu trwania świata wirtualnego.
Runner sprawdza publikację i komendy między porcjami do 4096 zdarzeń;
interwał UI nie wyznacza już kroków symulacji ani momentu przyjęcia komend.
Odczyt stanu i serializacja nadal należą do właściciela świata. Start,
zakończenie, błąd, Stop/reset i odpowiedź na komendę publikują stan od razu.
Wolna publikacja nie tworzy kolejki zaległych snapshotów.
TX/RX pozostają bajtami na sekundę wirtualną; okno pomiarowe wynika z faktycznego
postępu świata między próbkami. Nie zamykamy okna w połowie zdarzeń jednego
timestampu. Headless nie generuje okresowych snapshotów i próbkuje na końcu.
Nazwy `snapshotIntervalNanoseconds` i `snapshotIntervalMs` zostają w kontrakcie,
ale oznaczają teraz czas rzeczywisty. Historyczne wyniki wydajności z dawnym
interwałem wirtualnym zachowują opis ówczesnej konfiguracji.

Przewidujemy szybkie wykonanie, wykonywanie krokowe i opcjonalne tempo do
oglądania symulacji. Ręczne akcje użytkownika zapisujemy z przypisanym czasem
wirtualnym i kolejnością, jeżeli eksperyment ma być odtwarzalny.

Aktualizacja 2026-10-20: tryb HTTP/WS uruchamia się w stanie oczekiwania.
Frontend pobiera domyślną konfigurację z Go i wysyła ją komendą `startSimulation`
po kliknięciu Start. Dopiero poprawna konfiguracja powoduje utworzenie modeli
i rozpoczęcie czasu wirtualnego. Snapshoty zawierają status eksperymentu,
konfigurację i aktualny czas. Po zakończeniu można uruchomić nowy eksperyment;
odświeżenie strony odtwarza stan bez restartu. Jawne `-headless` nadal uruchamia
eksperyment bezpośrednio z CLI i kończy proces po wyniku.

Przycisk „Zatrzymaj i wyczyść” anuluje bieżący przebieg, również podczas
oczekiwania na tempo rzeczywiste. Właściciel porzuca cały model: silnik z kolejką
zdarzeń, łącza, klientów, połączenia i liczniki. UI wraca do stanu oczekiwania
z czasem zero i pustymi wynikami, zachowując konfigurację do kolejnego Start.
Oczekujące polecenia poprzedniego przebiegu nie przechodzą do następnego.

Eksperyment ma jawne okresy rozgrzewki, pomiaru, końca napływu oraz ograniczonego
czasu na zakończenie transferów w toku. Po limicie pozostałe transfery mają opisany
status. Periodyczne metryki, health checki i kontroler nie mogą utrzymywać
nieskończonej kolejki po zakończeniu eksperymentu.

Raport zapisuje wersję modelu, konfigurację, seed, reguły kolejności zdarzeń,
decyzje kontrolera i kompletne wyniki prób. Powtarzalność nie jest dowodem
zgodności z rzeczywistym systemem; tę weryfikujemy osobno w późniejszych etapach.

### 1.11. Zrealizowana minimalna migracja istniejącego TCP na DES

Historyczny opis zakresu zaimplementowanego na 2026-10-19. Rozdziela migrację
runtime'u od późniejszej rozbudowy protokołu i zasobów. Sformułowania o zmianach
w tej sekcji dotyczą przeprowadzonej migracji; aktualną kolejność określa
[aktualny plan commitów](#aktualny-plan-commitów--obowiązujący-2026-10-31).

Historyczna kolejność tej migracji: najpierw wirtualny czas i jawne łącza dla
istniejącej ścieżki TCP. Dalszą rozbudowę po tej migracji określa aktualizowana
sekcja 1.12; obowiązująca lista commitów znajduje się na początku dokumentu.
Testy automatyczne i projektowanie pod testowalność odkładamy na okres po tej
migracji. Na tym etapie nie rozbudowujemy protokołu, wag, kontraktu kontrolera
ani modelu aplikacyjnej kolejki backendu.

Zachowujemy istniejące pakiety `client`, `server`, `balancer`, `algorithms`
i `model`, zamiast przenosić całą logikę do nowego równoległego symulatora.
Zachowujemy format JSON i sposób prezentowania danych w UI. Obecne ograniczenia
TCP, p95 i pola CPU nadal muszą być jawnie opisane.

Migracja usuwa zależność modelowanego przepływu pakietów od gotowości gorutyn
do odbioru na kanałach. Emisja SYN, SYN-ACK, ACK, danych i FIN wynika z handlerów
oraz zdarzeń, a oczekiwanie na odpowiedź jest zapisanym stanem i timerem engine.
W tym kroku zachowujemy uproszczone reguły obecnego TCP; pełniejszy FSM i poprawa
zachowania protokołu należą do późniejszego zakresu z sekcji 1.6.

**Dwa nowe małe pakiety:**

- `engine`: wirtualne `Now() time.Duration`, kolejka `(czas, kolejność, callback)`,
  `ScheduleAt`, `ScheduleAfter`, `Cancel` i `RunUntil`. Bez zależności od modeli
  klienta, serwera czy balancera. W pierwszej wersji callback może być `func()`.
- `network`: kierunkowe łącze z czasem podróży pakietu, przepustowością,
  skończoną kolejką FIFO i opcjonalną stratą. Zależy od `engine`; dostarczenie
  można przekazać jako callback, np. `Transmit(sizeBytes, onArrival)`.
  Dzięki temu nie wymaga importowania pakietów endpointów.

Przesłanie zawsze planuje zdarzenie, również przy zerowym opóźnieniu. Nie
wywołuje odbiorcy bezpośrednio i rekurencyjnie przez cały łańcuch modeli.
Wysyłający przechwytuje kopię pakietu w chwili emisji; przyszły odbiór nie może
zobaczyć późniejszej mutacji tego samego wskaźnika.

**Zmiany w istniejących plikach:**

| Plik | Co zachowujemy | Co zmieniamy |
|---|---|---|
| `client/client.go` | Dane klienta, klucz, uproszczone reguły flag, stop-and-wait i retry. | Usuwamy pętle odbioru i oczekiwanie na kanały. `EstablishConnection` emituje SYN i wraca; `HandlePacket` reaguje na odpowiedź; dane są wysyłane jako kolejne zaplanowane akcje. |
| `server/server.go` | Stan backendu i dotychczasowe odpowiedzi transportowe. | `HandlePacketStream` staje się `HandlePacket`. Bez gorutyny na serwer, kanałów danych i blokowania. Statystyki okresowe, proby i drain korzystają z engine. |
| `balancer/balancer.go` | Tablice przypisań, `Route`, `SetAlgorithm`, `Tick` i dotychczasowa polityka wyboru. | Listenery zastępują `HandleClientPacket` oraz `HandleServerPacket`; mapy kanałów przechowują funkcje nadawcze. Cleanup, aktywność i health checks działają w czasie wirtualnym. |
| `algorithms/*` | Interfejs `Algorithm.Pick` i bieżące algorytmy. | Random otrzymuje kontrolowane źródło losowości należące do eksperymentu. Większą przebudowę schedulerów odkładamy. |
| `model/*` | Flagi, klucz przepływu i DTO dla UI. | Oddzielamy przerwę nadawcy od opóźnienia łącza. Znaczniki wewnętrznego czasu są odległością od początku symulacji. |
| `main.go` | Konfiguracja istniejącego scenariusza i uruchamianie serwera UI. | Tworzy engine, endpointy i łącza, wiąże je funkcjami, planuje klientów i uruchamia symulację do określonej chwili. Bez `WaitGroup` i kanałów `ready` dla modeli. |
| `http/hub.go` | Rzeczywiste HTTP/WS i format snapshotów. | Odczyt stanu wykonuje właściciel engine. UI otrzymuje odłączoną kopię; polecenia są przekazywane do właściciela, zamiast bezpośrednio mutować model z gorutyny HTTP. |

Połączenia składa `main`. Przykładowo funkcja wysyłająca klienta przechwytuje
pakiet i przekazuje go do `Link.Transmit`, którego callback dostarczenia wywoła
`lb.HandleClientPacket`. W analogiczny sposób wiążemy LB → backend i ścieżkę
powrotną. Nie wprowadzamy importów `client → balancer` ani `network → server`.

Topologia zrealizowana w minimalnej migracji: wspólne
łącza klient → LB i LB → klienci oraz osobna para kierunków dla każdego backendu.
Nie tworzymy nieświadomie osobnego pełnego pasma karty LB dla każdego klienta.
Plan dalszego różnicowania łączy i wydzielenia zasobów LB opisano w sekcji 1.8.1.

**Przebieg klienta po zmianie:**

1. Zaplanowane utworzenie klienta tworzy stan i rozpoczyna handshake.
2. SYN jest przekazany do funkcji nadawczej; metoda od razu wraca do engine.
3. Dostarczenie SYN-ACK wywołuje `HandlePacket`, który wysyła ACK i planuje
   rozpoczęcie zapisanej wcześniej transmisji.
4. Jeden segment danych oczekuje na potwierdzenie, tak jak obecnie. ACK planuje
   następny segment po skonfigurowanej przerwie nadawcy.
5. Brak odpowiedzi uruchamia zdarzenie timeoutu; odpowiedź unieważnia timer.
6. Zamknięcie ustawia stan obiektu i unieważnia zdarzenia, zamiast czekać na
   gorutyny lub zamykać kanały.

**Wszystkie źródła czasu migrują w tym samym zakresie:**

- `time.Now` / `time.Since` w stanie symulacji → odczyt i różnica `engine.Now`.
- `time.Sleep` dla przerw klienta i floodu → zaplanowanie następnej emisji.
- `time.Timer`, `AfterFunc` i `Context.WithTimeout` klienta → zdarzenia engine.
- Cleanup, proby zdrowia i próbkowanie licznika pakietów → zdarzenia okresowe.
- `DrainStartedAt`, czasy aktywności i początku połączenia → czas wirtualny.
- Chaos → jawna decyzja/opóźnienie przed dostarczeniem przez model łącza.

Zachowujemy uproszczony charakter obecnych health checków; ich odstępy,
dostarczenie odpowiedzi i timeouty muszą jednak wynikać ze zdarzeń. Nie dokładamy
teraz pełnego protokołu TCP proby. Zadania okresowe przestają się odnawiać po
zamknięciu modelu lub osiągnięciu granicy eksperymentu.

`context.Context` i sygnały OS mogą zostać na granicy uruchomionej aplikacji.
Kanały HTTP/WS oraz kolejka zewnętrznych poleceń też mogą zostać. Nie służą one
do symulacji pakietów ani do wyznaczania timeoutów połączeń.

Właścicielem engine i stanu modeli jest jedna gorutyna. Snapshot jest tworzony
przez nią i przekazywany do warstwy I/O przez ograniczony bufor najnowszej próbki.
Wolny WebSocket nie zatrzymuje modelowanego świata; można pominąć klatkę UI,
ale nie zdarzenie sieci. Tempo prezentacji może używać zegara ściennego poza
silnikiem, natomiast szybki tryb uruchomienia nie wykonuje takich oczekiwań.

Minimalna poprawka niezbędna do sensownego bandwidth: `Packet.Size` musi opisywać
bieżący segment, a nie cały strumień; trzeba też uwzględnić jego ostatni fragment.
Pełna poprawa Seq/Ack, FSM, okien i congestion control pozostaje późniejszym zakresem.
Poprawki blokującego lifecycle wykonujemy w zakresie koniecznym do przejścia
na zdarzenia, bez deklaracji naprawienia całej semantyki TCP.

**Zrealizowana kolejność migracji:**

1. Dodano niezależny engine i kierunkowe łącza.
2. Przygotowano handlery pakietów oraz funkcje nadawcze istniejących endpointów.
3. Przepięto klienta, serwer, balancer i wszystkie ich timery na wspólny engine.
4. Złożono topologię oraz harmonogram klientów w `simulation.go`, uruchamianym
   przez `main`, i odłączono UI od żywego stanu.
5. Usunięto starą ścieżkę kanałową i modelowe pętle oczekujące. Nie ma drugiego
   runtime'u obok DES.

Weryfikacja na tym etapie: kompilacja i ręczne uruchomienie małego scenariusza.
Nowe testy automatyczne są odłożone. Wyniki tej migracji nie stanowią walidacji TCP.

Uruchamianie udokumentowano w `README.md`. Domyślny runner czeka na Start z UI,
z domyślnym tempem 1 sekundy wirtualnej na rzeczywistą. Tempo 0 wykonuje model
bez oczekiwań. Flagi CLI dostarczają wartości początkowych formularza;
`-headless` pomija UI i HTTP, uruchamia model od razu, wypisuje raport JSON
i kończy proces. Flagi
określają m.in. czas końca, klientów, strumień, seed, parametry łączy i limit zdarzeń.
Metryki końcowe rozróżniają strumienie ukończone i nieukończone, a kolejki łączy
raportują odrzucenia i straty. Zamknięcie strumienia inicjuje uproszczone FIN/ACK.

Przeprowadzone sprawdzenia: `go build`, `go vet`, ręczne przebiegi z niepełnym
segmentem, bez backendów, z pełną stratą oraz skończoną kolejką. Powtórzony
scenariusz z tym samym seedem, losowym routingiem i stratami dał identyczny wynik
modelu po wyłączeniu czasu rzeczywistego z porównania. Domyślny scenariusz
200 klientów / 10 backendów / 10000 segmentów zakończył 200 strumieni i połączeń,
z zerem oczekujących zdarzeń. HTTP i ostatni snapshot WS działają po fast run.

### 1.12. Dalsza rozbudowa po migracji czasu

[Aktualny plan commitów](#aktualny-plan-commitów--obowiązujący-2026-10-31)
zastępuje wcześniejszą kolejność.
Stan wdrożenia i kolejność dalszych prac określa powyższa lista.
Wspólny kontrakt i adaptery są odłożone do Future.
Ta sekcja zachowuje zasady
poprawności i szczegóły lifecycle; nie stanowi osobnego harmonogramu prac.

**Historyczny problem: zniknięcie klienta — 2026-10-25; rozwiązany w commicie 16.**
Poniższy opis zachowuje uzasadnienie zmiany; aktualne zachowanie opisuje sekcja
wdrożonego commita 16. Przed tą zmianą
`Client.Shutdown()` wywołuje `OnClose`, a callback LB przez `forgetClient()`
bezpośrednio wywołuje `Server.ForgetConnection()`. Backend natychmiast traci
stan połączenia przez wspólną pamięć, zamiast wykryć zniknięcie klienta.
Zaplanować tę poprawkę po interfejsie CC, Tahoe, CUBIC i NewReno (12–14),
bez czekania na BBR (35), jako domknięcie stanu połączeń.
FIN/RST i timery zamykania wdrożono w commicie 15;
następnie w commicie 16 usuwamy bezpośrednie sprzężenie lifecycle klienta, LB
i backendu. SACK, ECN i delayed ACK realizujemy po tym domknięciu. Nie blokuje to
pierwszej implementacji okien ani congestion control, ale jest wymagane przed
walidacją awarii, przeciążeń i ataków. Wyniki tych eksperymentów nie mogą opierać
się na natychmiastowym zdalnym sprzątaniu stanu przez wspólną pamięć.

Rozdzielić poprawne zamknięcie FIN, reset RST i cichą awarię klienta bez
powiadomienia. Przy cichej awarii zatrzymujemy lokalną aktywność klienta;
stan LB i backendu pozostaje do wykrycia problemu przez ich własne mechanizmy
sieciowe i timeouty. Zwykłe ACK nie kończy połączenia. Zachować osobne sprzątanie
całego modelu przy Stop/reset symulacji, gdzie natychmiastowe zwolnienie
wszystkich zasobów jest zamierzone. Ten zakres wdrożono w commicie 16.

**Doprecyzowanie commita 16 — usunięcie backendu:** `RemoveServer()` nie może
wywoływać `Client.ShutdownWithReason(TransferBackendRemoved)` dla przypisanych
klientów. Usunięcie backendu lub jego wpisów w LB nie zatrzymuje bezpośrednio
zdalnych endpointów. Klient kończy połączenie na podstawie otrzymanego FIN/RST
albo własnych timeoutów i limitów retransmisji. Nie przenosimy istniejącego
połączenia na inny backend. Natychmiastowe sprzątanie całego modelu przy
Stop/reset pozostaje osobną operacją.

Podział na commity jest ustalony; szczegółowe kryteria weryfikacji i zakres
każdego mechanizmu doprecyzujemy przy jego realizacji. Ta aktualizacja
ujednolica dokumentację i nie wdraża kolejnych funkcji.

Scenariusze ataków, przeciążeń i mechanizmy obronne z wymagań inżynierki
rozwijamy na tej podstawie zgodnie z sekcją 1.13. W pierwszej migracji przenosimy
czas istniejącego generatora floodu do engine, bez deklaracji poprawnego modelu
ataku ani wdrażania nowych mechanizmów obronnych.

Warunki uznania podstawy za gotową:

- ta sama wersja, konfiguracja i seed dają ten sam przebieg modelu i wynik;
- bilans transferów rozróżnia ukończone, nieudane i pozostające w toku;
- retransmisja nie zwiększa liczby unikalnych dostarczonych bajtów;
- liczniki połączeń i zajętych zasobów nie stają się ujemne ani nie przepełniają;
- oczekiwane opóźnienia i wykorzystanie zasobów zgadzają się z prostymi
  scenariuszami, dla których znamy wynik z obliczeń;
- zmiana wag dotyczy nowych przepływów i nie przenosi istniejących;
- limity kolejek wywołują dokładnie zdefiniowane reakcje;
- koniec eksperymentu nie czeka bez końca na periodyczne ticki;
- szybkość porównujemy dla tej samej konfiguracji, wersji modelu i mechanizmów.

Przyspieszenie wynika z czasu wirtualnego i wybranego poziomu uproszczeń.
Nie gwarantujemy z góry przyspieszenia każdej symulacji ani arbitralnej
zgodności z rzeczywistością, np. 95%. Pierwszy etap nie wymaga IPVS ani
rzeczywistych socketów jako mechanizmu modelowanego ruchu.

### 1.13. Scenariusze i mechanizmy z wymagań inżynierki

Zakres wynika z `plan/thesis-main-impl.md`. Poniższe funkcje pozostają w planie,
ale ich rozbudowa następuje po minimalnej migracji czasu. Wymagają odpowiednio
dopracowanego TCP, modelu zasobów, metryk i sterowania; sama kolejka zdarzeń
nie nadaje im poprawnej semantyki.

**Przypisanie do epików — 2026-11-19:** sieciowe health checks mają
numer 25; scenariusz SYN flood 37, backlog i limity handshake 38, rate limiting 39,
SYN cookies backendu 40, a wspólne scenariusze porównawcze ochrony 41.
Zakresy te należą do E7, po algorytmach LB z E6. E7 obejmuje również obserwacje,
scoring i automatyczne sterowanie; BBR i polityka kolejki nie są jego warunkami
wstępnymi. To plan, bez wdrożenia ataków, ochrony ani kontrolera w tej aktualizacji.

**SYN flood:**

**Podział prac — 2026-11-24:** E7.8 obejmuje wyłącznie generator ruchu SYN-only
oraz jego konfigurację i sprawdzenie. Dalszy opis obejmuje także zachowanie
istniejącego TCP i odrębną rozbudowę zasobów; nie rozszerza zakresu E7.8.

1. Scenariusz określa początek i koniec ataku, tempo emisji oraz sposób
   generowania adresów i portów źródłowych. Generator planuje kolejne emisje
   w czasie wirtualnym; nie uruchamia gorutyny na atakującego.
2. Nowe próby mają odrębne klucze przepływów. Generator nie odpowiada końcowym
   ACK na SYN-ACK. Ruch legalnych klientów jest generowany niezależnie i może
   działać przed atakiem, w jego trakcie i po nim.
3. Backend po przyjęciu nowego SYN tworzy stan SYN-RECEIVED i zajmuje miejsce
   w skończonej kolejce półotwartych połączeń. Planuje odpowiedź, retransmisje
   SYN-ACK oraz wygaśnięcie zgodnie z konfiguracją modelu TCP.
4. Powtórzony SYN tego samego połączenia obsługujemy jako duplikat/retransmisję;
   nie zajmuje kolejnego miejsca. Poprawny ACK kończy handshake, a wygaśnięcie
   zwalnia zasób. Liczniki zmieniają się dokładnie raz przy odpowiednim przejściu.
5. Pełna kolejka wywołuje zdefiniowaną reakcję, np. odrzucenie nowego SYN.
   Osobno uwzględniamy pojemność tablicy przepływów LB oraz zasoby łączy.
   Miejsce odrzucenia i jego powód są częścią wyniku eksperymentu.

**Ochrona przed atakiem:**

- Limity handshake określają dopuszczalną liczbę i/lub tempo nowych prób
  oraz miejsce egzekwowania limitu: LB lub endpoint backendu.
- Rate limiting może korzystać z token bucket aktualizowanego czasem wirtualnym.
  Konfiguracja określa jednostkę limitu, np. SYN/s lub bajty/s, pojemność burstu
  oraz zakres: globalny, usługa lub źródło. Nie wymaga tickera czasu rzeczywistego.
- SYN cookies modelujemy w endpointzie kończącym handshake: odpowiedź koduje
  informację potrzebną do weryfikacji, a stan połączenia powstaje po poprawnym ACK.
  Wymaga to rozszerzenia uproszczonego TCP. Przy forwardingu L4 cookies backendu
  nie chronią automatycznie tablicy przepływów LB. SYN proxy na LB byłoby osobnym
  rozszerzeniem modelu i nie jest założeniem pierwszej migracji.
- Mechanizmy można włączać i wyłączać w konfiguracji. Porównanie obejmuje
  skuteczność wobec ataku i skutki dla legalnego ruchu.

**Pozostałe scenariusze i funkcje:**

| Wymaganie | Reprezentacja w czasie wirtualnym |
|---|---|
| Skoki ruchu i przeciążenia | Zakres epica konfiguracji czasowej (1.8.6, podstawy 23–24): fazy ruchu bazowego, burstu/skoku i powrotu, sterowanie przyszłymi przyjściami i profilami transferów. Przeciążenie wynika z ograniczeń łączy, kolejek i hostów; koniec burstu nie usuwa trwających połączeń. |
| Awaria, degradacja i powrót backendu | Zdarzenia scenariusza zmieniają fizyczną dostępność lub wydajność. Kontroler poznaje ich skutki przez obserwacje. |
| Health checking | Zdarzenia wysłania proby, odpowiedzi i timeoutu; określone progi sukcesów/porażek. Proby korzystają z zasobów zgodnie z wybranym profilem. |
| Dynamiczny scoring i adaptive routing | Okresowy odczyt obserwowanych metryk, obliczenie score i aktualizacja polityki wyboru. Nowe przepływy korzystają z bieżących wag; istniejące zachowują backend. |
| Self-healing i stabilizacja | Decyzje kontrolera zmieniają wagi lub dopuszczenie nowych przepływów. Fizyczna dostępność, zaobserwowane zdrowie i stan administracyjny pozostają oddzielne. Badamy również oscylacje wag i czas powrotu do stabilnej pracy. |
| Predykcja ML | Ten sam cykl obserwacji i decyzji, z predykcją kondycji lub wagi. Wejście zawiera wyłącznie informacje dostępne do danego czasu wirtualnego. Przyszłe wyniki mogą służyć jako etykiety treningowe offline, ale nie jako wejście podczas eksperymentu. |
| Konfiguracje 1/2/4 backendy, 1000 klientów i połączeń | Parametry scenariusza określają liczbę klientów i połączeń, ilość danych, tempo oraz czas generowania ruchu. Sama liczba klientów nie definiuje obciążenia. |
| Wizualizacja, próbkowanie i eksport | Backend publikuje próbki WS według interwału czasu rzeczywistego, z czasem wirtualnym pomiaru. Plan Results (1.8.7) zbiera je na froncie i zapisuje historię po poprawnym końcu lub Stop z zapisem; JSON/XLSX zachowują konfigurację, seed i metryki. |

Miary skuteczności obejmują powodzenie i czas zestawienia legalnych połączeń,
timeouty, odrzucenia, zajętość zasobów, goodput, p95/p99 określonych miar transportu
oraz czas wykrycia i ustąpienia problemu. Wyniki ukończonych transferów raportujemy
razem z nieudanymi i częściowo dostarczonymi danymi.
Porównania konfiguracji wykorzystują kontrolowane scenariusze i źródła losowości.

Wykorzystanie CPU/RAM procesu Go i czas wykonania eksperymentu opisują koszt
symulatora. Obciążenie symulowanego backendu i balancera wynika z ich modelu
zasobów. Takie rozdzielenie pozwala wykonać eksperyment szybciej od czasu
rzeczywistego, zachowując przeciążenie i współbieżność badanego świata.

### 1.14. Dokumenty odniesienia

- TCP: https://www.rfc-editor.org/rfc/rfc9293.html
- RTO: https://www.rfc-editor.org/rfc/rfc6298.html
- Kontrola przeciążenia: https://www.rfc-editor.org/rfc/rfc5681.html
- ECN: https://www.rfc-editor.org/rfc/rfc3168.html
- RSS i skalowanie przetwarzania sieciowego: https://docs.kernel.org/networking/scaling.html
- NAPI: https://docs.kernel.org/networking/napi.html
- Budżety i ustawienia hosta Linux: https://docs.kernel.org/admin-guide/sysctl/net.html
- DRR w Linux traffic control: https://man7.org/linux/man-pages/man8/tc-drr.8.html
- FQ-CoDel: https://www.rfc-editor.org/rfc/rfc8290.html
- SYN flood i mechanizmy obronne: https://www.rfc-editor.org/rfc/rfc4987.html
- Silnik zdarzeniowy: https://www.nsnam.org/docs/release/3.39/manual/html/events.html
- Przykład rozbudowanych modeli i walidacji TCP: https://www.nsnam.org/docs/models/html/tcp.html

### 1.15. Plan kalibracji i walidacji względem prawdziwego systemu

**Deferred stage 10 — 2026-12-05:** this section is a method for later scientific
work. The current stages 1–9 do not install or run ns-3, calibrate Linux/IPVS,
or establish real-system accuracy. The user's manual final review is still
pending; local regression parity and agent reviews are separate evidence.

**Ustalenie — 2026-10-25.** Spójność wewnętrzna, powtarzalność i benchmark
szybkości silnika nie potwierdzają dokładności modelu. Przed przypisaniem
parametrów do konkretnego systemu określić, jakie jego zachowania odtwarzamy,
na jakich danych dopasowujemy model i na jakich niezależnie go sprawdzamy.

W aktualnej kolejności commit 42 obejmuje porównanie TCP z ns-3, a 44 pomiary
IPVS i kalibrację profilu rzeczywistego systemu. Metodykę można przygotować
wcześniej, ale pomiary nie są warunkiem implementacji TCP ani jawnie
eksperymentalnego modelu hosta. Przed walidacją z ns-3 obowiązują końcowe
sprawdzenie granic klienta i TCP, review autora oraz poprawki i uzupełnienie testów.
Przed późniejszymi testami innych balancerów i tworzeniem adapterów sprawdzić
również zmiany wprowadzone po tym review; szczegóły zapisano w końcowym TODO.

**System referencyjny i zapis profilu:**

- Wskazać konkretny LB i tryb forwardingu, topologię oraz kierunki ruchu.
  Socketowe proxy i centralny forwarder IPVS wymagają osobnych profili;
  ich kosztów i zachowania TCP nie traktować jako zamiennych.
- Zapisać CPU, przydział rdzeni i affinity, RAM, system/kernel, wersję LB,
  interfejsy/NIC lub veth, środowisko natywne/VM/kontener, MTU/MSS, qdisc,
  bufory i limity przepływów, konfigurację TCP oraz TSO/GSO/GRO i inne offloady.
  Utrwalić również skalowanie okna, wariant recovery (klasyczny/PRR), profil
  interfejsów LB-NIC i rzeczywiste współdzielenie limitów z 1.8.2a.
- Jednoznacznie zdefiniować, czy liczymy ramki na medium, segmenty TCP czy
  jednostki przetwarzane w stosie. Offloady mogą zmieniać relację tych liczników.
  Pierwszy profil może świadomie wyłączać offloady dla prostszego porównania.
- Rozdzielić generator ruchu, LB i odbiorcę. Jeśli współdzielą sprzęt lub VM,
  odnotować i ograniczyć konkurencję o zasoby oraz zweryfikować, że wynik nie
  jest limitem generatora, odbiorcy ani samego łącza.

**Macierz eksperymentów:** dobrać kontrolowane kombinacje rozmiarów pakietów,
liczby i tempa nowych połączeń, istniejących przepływów, liczby dostępnych
rdzeni, RTT, przepustowości i pojemności kolejek. Uwzględnić ruch w obu
kierunkach, obciążenie niskie i bliskie nasycenia, przeciążenia oraz bursty.
Oddzielić ustalone przepływy od kosztu tworzenia połączeń. Ustalić okresy
rozgrzewki i pomiaru, powtórzenia oraz przebiegi wystarczająco długie do
obserwowania kolejek i timeoutów. Początkowe pomiary zmieniają po jednym
czynniku; późniejsze sprawdzają interakcje i mieszane obciążenia.

**Parametry dopasowywane i pomiary:**

- Na początek wyznaczyć efektywny średni koszt CPU obsługi pakietu, osobno
  dla LB i endpointu backendu; dodatkowy koszt nowego połączenia dopasować,
  jeśli dane uzasadniają jego wydzielenie. Rozkład kosztów jest późniejszą opcją.
- Przybliżenie kosztu to suma czasu CPU przypisanego obsłudze ruchu na
  zaangażowanych rdzeniach, po odjęciu tła, podzielona przez liczbę obsłużonych
  jednostek. Uwzględnić pracę systemową, IRQ i softirq, bez podwójnego liczenia.
  Sam czas procesu LB, licznik wywołań softirq ani RTT nie wystarczają.
- Równolegle mierzyć pps, bajty i unikalny payload, dropy według miejsca,
  nowe/aktywne połączenia, wykorzystanie CPU oraz opóźnienia i kolejki tam,
  gdzie pozwala na to instrumentacja. Zmierzony czas oczekiwania pozostaje
  wynikiem walidacji; nie naliczać go ponownie jako kosztu przetwarzania.
- Sprawdzić skalowanie na kilka rdzeni zamiast zakładać, że wydajność zawsze
  rośnie liniowo. Granice poprawności prostego profilu powinny być jawne.

**Rozdzielenie kalibracji od walidacji:** scenariusze do dopasowania parametrów
wybrać osobno od scenariuszy sprawdzających przewidywania. Zachować również
niewidziane kombinacje parametrów, nie tylko powtórzenia tych samych warunków.
Dla eksperymentów losowych użyć wielu seedów i raportować niepewność wyników;
powtórzenia jednego seedu sprawdzają powtarzalność, nie różnorodność przebiegów.
Przyszłe dane treningowe ML również oddzielić od scenariuszy oceny polityki.

**Kryteria akceptacji:** przed dopasowaniem zapisać dopuszczalny błąd każdej
wybranej miary: przepustowości/goodputu, pps, czasu handshake, RTT/percentyli,
liczby strat/timeoutów i momentu nasycenia CPU. Ustalić okno pomiaru, jednostkę,
sposób porównania i liczbową tolerancję; przy wartościach bliskich zeru użyć
również tolerancji absolutnej. Konkretne progi wymagają ustalenia dla pytania
badawczego. Nie zastępować ich jedną deklaracją typu „95% dokładności”.

Wynik kalibracji zapisuje parametry, ich niepewność, zakres zastosowania,
konfigurację systemu i surowe dane/skrypty. Profil sprzętu otrzymuje oznaczenie
zwalidowanego dopiero po niezależnym sprawdzeniu. Publikowane wyniki innego
systemu mogą pomagać w doborze eksperymentów, ale nie stają się automatycznie
naszym domyślnym kosztem pakietu. Nie ustalono jeszcze zmierzonej wartości
domyślnej w mikrosekundach na pakiet.

Źródła metodyki i narzędzi, nie gotowych wartości profili:

- Linux pktgen: https://docs.kernel.org/networking/pktgen.html
- Czasy CPU w `/proc/stat`: https://docs.kernel.org/filesystems/proc.html
- perf stat: https://man7.org/linux/man-pages/man1/perf-stat.1.html
- Offloady segmentacji/agregacji: https://docs.kernel.org/networking/segmentation-offloads.html
- Metodyka benchmarków sieciowych: https://www.rfc-editor.org/rfc/rfc2544.html

#### 1.15.1. Zakres topologii i narzędzia do porównań

**Doprecyzowanie z dyskusji — 2026-10-31.** Większa szczegółowość nie daje
automatycznie większej dokładności. Uproszczony, skalibrowany model hosta
może lepiej przewidywać nasycenie CPU niż eksperyment pomijający jego koszt,
ale trzeba to wykazać na danych. ns-3 również można rozszerzyć o taki model;
sam fakt dodania zasobów hosta nie stanowi przewagi nad całym narzędziem.

**ns-3:** można dopisać własny model LB w C++, korzystając z gotowych modeli
łączy, kolejek i transportu. Badanie bez kosztu CPU nadal może obejmować
przeciążenia sieci, RTT, straty, czas ukończenia przepływu i fairness, a nie
wyłącznie throughput. Założenie to musi być jawne i adekwatne do eksperymentu.
Nie zakładamy, że wszystkie projekty ns-3 mają taki sam zakres hosta.

Obsługa zdarzenia sama nie zużywa czasu wirtualnego. Domyślny stos sieciowy
nie wyznacza automatycznie kosztu przetwarzania pakietu przez konkretny CPU
Linuxa. Taki koszt wymaga własnego modelu zakończenia pracy i zajętości zasobu,
zgodnie z 1.8.3. Czas wykonania kodu symulatora na rzeczywistym komputerze
nie zastępuje tego modelu. [Zasady zdarzeń ns-3](https://www.nsnam.org/docs/manual/html/events.html).

Przykładowy [projekt LB w ns-3](https://github.com/srikrishna-ps/load-balancer)
realizuje klientów UDP, wybór backendów i opóźnienia ich przetwarzania oraz
porównuje m.in. RR, WRR i LC. To przykład sposobu budowy eksperymentu, nie
zwalidowany odpowiednik IPVS/TCP ani dowód pełnego modelowania zasobów CPU.

**Równoważenie tras w literaturze:** [repozytorium Hermes/ns-3](https://github.com/snowzjx/ns3-load-balance)
udostępnia wiele takich metod. Ich celem jest wykorzystanie różnych dróg do
tego samego celu, nie wybór backendu jak w IPVS. Flowlet to seria pakietów
oddzielona od następnej odpowiednio długą przerwą; flowcell to blok danych
o ustalonej wielkości. Nie wszystkie metody mierzą przeciążenie ścieżek.

| Metoda | Główna zasada |
| --- | --- |
| [Hermes](https://www.cse.ust.hk/~kaichen/papers/hermes-sigcomm17.pdf) | RTT, ECN i straty pomagają wykryć przeciążenie lub awarię i zdecydować o zmianie ścieżki. |
| [Per-flow ECMP](https://www.rfc-editor.org/rfc/rfc2992.html) | Hash przypisuje przepływ do równorzędnej trasy, bez pomiaru jej aktualnego przeciążenia. |
| [CONGA](https://people.csail.mit.edu/alizadeh/papers/conga-sigcomm14.pdf) | Przełączniki przekazują informacje o przeciążeniu ścieżek; kolejne flowlety trafiają na mniej obciążone. |
| [DRB](https://conferences.sigcomm.org/co-next/2013/program/p49.pdf) | Rozdziela pakiety według specjalnego round-robin, równoważąc również wykorzystanie łączy pośrednich. |
| [Presto](https://conferences.sigcomm.org/sigcomm/2015/pdf/papers/p465.pdf) | Rozsyła flowcelle około 64 KB różnymi trasami; odbiorca przywraca kolejność pakietów. |
| [Weighted Presto](https://conferences.sigcomm.org/sigcomm/2015/pdf/papers/p465.pdf) | Rozszerzenie Presto: kontroler ustala wagi tras, a flowcelle są rozdzielane proporcjonalnie. |
| [FlowBender](https://www.cs.uic.edu/~balajee/papers/flowbender.pdf) | Po wykryciu przeciążenia zmienia pole haszowane przez ECMP, próbując przenieść przepływ na inną drogę. |
| [CLOVE](https://www.cs.princeton.edu/~jrex/papers/clove16.pdf) | Wirtualny switch hosta poznaje ścieżki i ich przeciążenie oraz steruje wyborem drogi przy istniejącym ECMP. |
| [DRILL](https://conferences.sigcomm.org/hotnets/2015/papers/ghorbani.pdf) | Switch wybiera wyjście per pakiet, korzystając z lokalnych długości kolejek i losowego próbkowania. |
| [LetFlow](https://people.csail.mit.edu/alizadeh/papers/letflow-nsdi17.pdf) | Losuje ścieżkę per flowlet i wykorzystuje zależność wielkości flowletów od warunków ruchu. |

Lista służy jako kontekst badawczy. Nie dopisujemy tych metod do aktualnej
listy polityk wyboru backendu ani nie zakładamy, że są wymienne z RR/LC.

**Mininet:** możliwe środowisko kontrolowanych eksperymentów z prawdziwym
Linuksem, TCP i IPVS. Procesy korzystają z zasobów maszyny gospodarza;
ograniczenia CPU, konfigurację sieci i konkurencję o sprzęt trzeba uwzględnić
w pomiarze. Nie jest automatycznie referencją dla dowolnego innego procesora.
[Opis Mininet](https://mininet.org/overview/).

**SimGrid + ns-3:** możliwa referencja łącząca model zasobów CPU SimGrid
z pakietową siecią ns-3. Integracja istnieje, ale udostępnia ograniczony zakres
modeli i topologii obu narzędzi; zaawansowany LB może wymagać jej rozszerzenia.
SimGrid opisuje pracę CPU i współdzielenie rdzeni w sposób abstrakcyjny, nie
odtwarza instrukcji procesora ani stosu Linuxa. Koszt obsługi pakietów LB,
powiązanie tej pracy z ograniczoną pulą zasobów i parametry kalibracji nadal
trzeba zdefiniować. Samo włączenie integracji nie daje modelu kosztu IPVS.
[Modele CPU i integracja ns-3](https://simgrid.org/doc/latest/Models.html).

Dobór narzędzia zależy od sprawdzanego zachowania: porównanie transportu
i kolejek z ns-3, a kalibracja rzeczywistego hosta/LB na kontrolowanym systemie
Linux. Rozbudowana topologia w ns-3 lub SimGrid + ns-3 pozostaje opcjonalnym
eksperymentem referencyjnym. Nie zmienia to zakresu walidacji istniejącego
modelu w punktach 42 i 44; dawne punkty 43 i 45 należą do badawczego Future Work.

## Future Work: modele Low i Medium oraz adaptive fidelity

**Praca badawcza — odłożona 2026-12-01, poza bieżącym planem i E9.**
Dawna sekcja 1.16 i zakresy 43/45 pozostają tu wyłącznie jako zapis przyszłych
badań, bez terminu realizacji i bez zobowiązania do implementacji na potrzeby
obecnej pracy inżynierskiej. Nie dopisujemy ich do listy optymalizacji
zachowujących szczegółowość i wynik tego samego modelu.

**Pomysł do zachowania — 2026-10-25.** Rozważyć symulację o kilku poziomach
szczegółowości (*multi-fidelity simulation*): roboczo `low`, `medium` i `high`.
Potencjalną przewagą byłoby znacznie szybsze wykonywanie eksperymentów przy
zmierzonej, niewielkiej utracie trafności wyników i wyboru polityki L4.
To hipoteza badawcza, a nie potwierdzona cecha obecnej implementacji.

**Pytanie badawcze:** jak bardzo można uprościć model TCP i współdzielenia
zasobów sieci, zachowując poprawność oceny polityk load balancingu w różnych
warunkach opóźnień, przeciążeń, strat i awarii?

Roboczy podział, bez zatwierdzania teraz dokładnego zakresu mechanizmów:

| Poziom | Sposób modelowania | Skąd może wynikać oszczędność |
| --- | --- | --- |
| Low | Model przepływowy: przybliżony koszt zestawienia, tempo przesyłania bajtów zależne od dostępnego pasma, RTT, strat i współdzielenia zasobów. | Brak zdarzeń dla każdego segmentu i ACK; aktualizacja przy zmianach przepływów, ograniczeń lub istotnego stanu. |
| Medium | Grupowanie danych/segmentów i zdarzeń, model okien oraz uproszczone RTT/RTO i odzyskiwanie strat. | Mniej zdarzeń niż w modelu pakietowym, przy zachowaniu wybranych sprzężeń transportu i kolejek. |
| High | Najdokładniejszy przyjęty profil: stany połączenia, bajtowe SEQ/ACK, cwnd/rwnd, RTT/RTO, retransmisje i kolejki per pakiet. | Punkt odniesienia dla tańszych profili; koszt i wierność również wymagają pomiaru. |

High oznacza jawnie zdefiniowany profil, nie odtworzenie całego TCP ani stosu
Linuksa. Uzgodnione rozszerzenia SACK, ECN, Tahoe/Reno, NewReno, CUBIC, BBR i delayed ACK
mają własne pozycje w aktualnym planie commitów oraz opis w sekcji 1.6.
Eksperyment wybiera jeden algorytm kontroli przeciążenia i wspierane opcje;
High nie oznacza jednoczesnego uruchomienia wszystkich algorytmów.
Profil stop-and-wait pozostaje historycznym baseline, bez etykiety zwalidowanego
High. Zakres nadal obejmuje L4 i transfer bajtów, bez modelu aplikacji.

Low nie może polegać tylko na wyłączeniu kilku funkcji przy zachowaniu tej samej
liczby zdarzeń. Musi wykonywać istotnie mniej pracy. Uproszczenie transportu może
wymagać również agregacji kolejek i ruchu na łączach; trzeba zatem opisać cały
profil abstrakcji sieci, a nie wyłącznie przełączniki TCP. Limity zasobów nadal
muszą wpływać na transfer. Profil hosta/CPU dokumentujemy oddzielnie i utrzymujemy
porównywalny, aby nie przypisać przyspieszenia TCP zmianie innych założeń.

**Wspólna podstawa porównania:** te same natywne scenariusze, identyfikatory,
obciążenie, momenty przyjścia i harmonogram zmian, algorytm LB oraz definicje
metryk. Poziom i wersję modelu zapisywać w konfiguracji i raporcie. Jeden poziom
wybieramy przed Start i zachowujemy przez cały przebieg pierwszej wersji.
To wewnętrzne profile naszego symulatora; wspólny kontrakt wielu load balancerów
i jego adaptery są odłożone do Future, poza aktualną listą commitów.

Zmniejszenie rozdzielczości zmienia znaczenie części obserwacji. Liczba
symulowanych pakietów, dropy pojedynczych pakietów czy konkretne retransmisje
mogą być w Low niedostępne lub estymowane. Raport musi odróżnić takie wartości
od bezpośredniego pomiaru i od zera. Ten sam seed nie zapewnia identycznych strat
konkretnych pakietów między modelami o różnej granulacji; określić sposób
generowania wspólnych warunków oraz używać niezależnych replikacji.

**Walidacja i pomiar przewagi, razem z zasadami 1.15:**

1. Zweryfikować High względem dopasowanego ns-3 oraz wybranych eksperymentów
   na rzeczywistym Linux TCP/IPVS, np. w kontrolowanym środowisku Mininet.
   Zgodność z innym symulatorem nie zastępuje walidacji względem rzeczywistości.
2. Porównać Low/Medium z High, a wybrane przypadki również z referencją
   zewnętrzną. Dane dopasowania oddzielić od niewidzianych scenariuszy oceny.
3. Osobno dla każdej miary raportować błąd goodputu, czasów handshake/transferu,
   p95/p99, success rate, timeoutów i wyników nieukończonych. Percentyle samych
   sukcesów zawsze zestawiać z liczbą porażek i transferów w toku.
4. Sprawdzić, czy poziomy wskazują te same dobre polityki LB: zgodność rankingów,
   odwrócenia par i stratę wyniku spowodowaną wyborem polityki na tańszym modelu.
   Kryterium wyboru ustalić wcześniej; nie istnieje jeden ranking niezależny od
   tego, czy optymalizujemy goodput, powodzenie czy opóźnienia.
5. Mierzyć rzeczywisty czas wykonania, szczytową pamięć i liczbę zdarzeń na tym
   samym sprzęcie, przy tych samych granicach pomiaru oraz trybie telemetrii.
   Oddzielić koszt modelu od raportowania/UI i zachować osobny pomiar E2E.
   Porównywać również z dopasowanym ns-3/innymi narzędziami, zanim ogłosimy
   przewagę nad nimi. Samo Low szybsze od naszego High tego nie dowodzi.

Macierz powinna objąć stabilne warunki i stopniowo: heterogeniczne RTT/pasmo,
krótkie/długie transfery, przeciążenia, straty, bursty, awarie oraz scenariusze
ataków, w tym SYN flood i duże fale retransmisji. Dla każdego profilu określić,
które przypadki rzeczywiście potrafi reprezentować; model przepływowy nie staje
się przez samą nazwę narzędziem do badania zalewu SYN. Wyznaczyć zakres, w którym
tańszy model wystarcza, oraz obszary wymagające High. Brak potrzeby większej
szczegółowości w danym zakresie również stanowi użyteczny wynik.

Przykładowe **33,3x przyspieszenia i 4% błędu p99** z dyskusji są wyłącznie
ilustracją możliwego wyniku, nie naszym pomiarem ani obiecanym celem. Tolerancje
i niepewność wyników określić per miara przed oceną, także dla wartości bliskich
zeru. Potencjalny temat artykułu: *Accuracy–Performance Trade-offs in
Multi-Fidelity Simulation of Layer-4 Load Balancing Systems*.

**Adaptive fidelity — również wyłącznie badawcze Future Work.** Najpierw osobne, stałe poziomy
i ich walidacja; Medium dodawać, jeśli daje sensowny kompromis ponad Low/High.
Później można badać automatyczny dobór profilu przed Start, a na końcu zmianę
szczegółowości w trakcie połączenia. Ten ostatni wariant wymaga spójnego
przenoszenia stanu TCP, potwierdzonych bajtów, danych w locie, kolejek, okien,
timerów, losowań i zaplanowanych zdarzeń, bez podwójnego dostarczania danych.
Nie jest to zwykła zmiana flagi w działającym engine.

Sam pomysł wielu poziomów i przełączania nie stanowi potwierdzonej nowości.
Wkładu szukać w zmierzonej relacji koszt–trafność decyzji dla L4 oraz w granicach
stosowalności uproszczeń. Punkty odniesienia do dalszego przeglądu literatury:

- [Modele SimGrid](https://simgrid.org/doc/latest/Models.html): analityczne CM02/LV08
  oraz integracja z pakietowym ns-3 pokazują istniejący kompromis szybkości
  i szczegółowości; nie zakładać pierwszeństwa tej idei.
- [Hybrid PDES Simulation of HPC Networks Using Zombie Packets](https://doi.org/10.1145/3682060):
  wcześniejsze badanie modelu hybrydowego i zachowania stanu przy powrocie
  do dokładnej symulacji sieci HPC, a nie gotowa walidacja naszego modelu TCP/L4.

Cała ta sekcja jest zapisem przyszłych badań: stałe Low/Medium, agregacja
przepływów/segmentów, automatyczny dobór i przełączanie szczegółowości w czasie.
Nie obejmuje bieżących commitów, zmiany kontraktu scenariusza ani E9.

## Future Work: równoległość i komunikacja między procesami

**Odłożone — 2026-12-01. Poza bieżącym planem i E9, bez terminu realizacji.**
Dotyczy całej rozbudowy równoległego wykonywania obliczeń i symulacji.
Historyczne numery 48–50 opisują poprzedni podział PDES; nie są aktualnymi
commitami do wykonania. Zachowujemy poniższe pomysły i warunki poprawności
do ewentualnego ponownego rozplanowania po optymalizacjach sekwencyjnych.
Wdrożone asynchroniczne I/O HTTP/WS i writer PostgreSQL zachowują swój zakres.

### Niezależne przebiegi i sesje

- Równoległe wykonywanie odizolowanych światów headless zwiększa przepustowość
  serii eksperymentów lub treningu; pojedynczy świat może nadal być sekwencyjny.
- Każdy świat posiada osobny engine, kolejkę, zegar wirtualny, stan modeli,
  wagi backendów i RNG. Nie współdzielić mutowalnego stanu modeli między runami.
- Osobne procesy headless i wielosesyjność UI to warianty do późniejszego wyboru.
  Szczegóły kierowania komend i snapshotów opisuje
  [Future: niezależne sesje](#future-niezależne-sesje-symulacji).
- Ustalić limit równoległych runów i budżet CPU/RAM. Wzrost liczby eksperymentów
  na sekundę nie oznacza skrócenia czasu pojedynczej symulacji.

### Workery na odłączonych danych

Worker może otrzymywać kosztowne, niezależne obliczenia z jawnym czasem
i niezmiennymi danymi. Nie odczytuje współdzielonego `engine.Now()` ani stanu
świata. Właściciel modelu stosuje wynik w ustalonej kolejności i sprawdza jego
aktualność; wcześniejsze zdarzenie może wymagać odrzucenia wyniku lub ponownego
obliczenia. Zachować deterministyczność i kolejność publikacji. Ocenić ten wariant
dopiero po znalezieniu obliczeń uzasadniających koszt delegowania.

### PDES: konserwatywny prototyp i opcjonalny rollback

PDES (Parallel Discrete Event Simulation) dzieli model na procesy logiczne (LP)
z własnym stanem, kolejką i zegarem wirtualnym. LP może być obsługiwany przez
gorutynę, bez osobnego procesu systemowego.

1. Najpierw wydzielić LP i ich komunikaty, ale wykonywać je sekwencyjnie.
   Porównać wynik i ślad zależnych zdarzeń ze starym DES. Uwzględnić TCP,
   wspólny ingress/Egress, mapowania LB, kontroler, RNG oraz anulowanie timerów.
2. Konserwatywny prototyp wykonuje pracę tylko do bezpiecznej granicy czasu.
   Wyznaczyć lookahead dla komunikatów i anulowania; zerowe opóźnienia mogą
   ograniczyć równoległość. Zachować remisy, priorytety, postęp i zakończenie.
   Wspólne zasoby LB sprawiają, że sam podział na klientów nie daje niezależności.
3. ACK z 10 ms musi nadal móc anulować timeout z 11 ms, również gdy inny worker
   już pobrał ten timeout. Sam porządek pobierania nie gwarantuje porządku wykonania.
   Identyfikatory, remisy i losowania nie mogą zależeć od schedulera workerów.
4. Zewnętrzne akcje i zegar rzeczywisty wymagają jawnego punktu przyjęcia oraz
   zapisu harmonogramu do odtwarzania. Uwzględnić komunikaty i kroki kontrolera.
5. Porównać różne liczby workerów, seedy, straty, zerowe opóźnienia i przeciążenia:
   poprawność, ślad zdarzeń, czas, pamięć, koszt synchronizacji i rozkład pracy.
   Oddzielać zdarzenia modelu od barier/komunikatów. Zachować DES jako referencję.
6. Optymistyczny PDES z rollbackiem jest dalszą opcją. Wymaga odtwarzania TCP,
   kolejek, timerów i RNG oraz zatrzymania publikacji wyników, które mogą być cofnięte.

### Kolejki lock-free

Rozważyć je dla wybranego podziału, po wykazaniu istotnego kosztu komunikacji.
Kolejka zdarzeń nadal wybiera najwcześniejszy czas i ustaloną kolejność remisów;
zwykłe FIFO lock-free nie zastępuje heapa ani synchronizacji przyczynowej PDES.
Sam dostęp wielu gorutyn do jednej kolejki nie tworzy poprawnej symulacji równoległej.

### RL: wiele światów, grupowanie predykcji i shared memory

- Wiele niezależnych światów może dostarczać doświadczenia i otrzymywać decyzje.
  Jeden właściciel modelu/optimizera porządkuje aktualizacje; każdy świat zachowuje
  własne wagi backendów. Inference identyfikuje wersję modelu i krok danego runu.
- Grupowanie predykcji oprzeć na pomiarach. Ograniczyć kolejkę obserwacji i nie
  wymagać, aby wszystkie światy jednocześnie dochodziły do granicy kroku.
- Zacząć od zwykłego IPC; shared memory rozważyć dopiero przy wykazanym koszcie
  komunikacji, z jawną własnością buforów i synchronizacją między procesami.
- Asynchroniczny trening wymaga ustalenia dopuszczalnego opóźnienia wersji polityki
  i algorytmu uczenia. Kolejność doświadczeń z wielu procesów może zmienić wynik
  mimo tego samego seeda. Zachować ocenę zamrożonej polityki i odtwarzanie akcji.

Nie zakładamy liniowego skalowania. Każdy z tych wariantów wymaga osobnego
planu, review, sprawdzenia niezmienników i pomiarów względem wersji sekwencyjnej.

## Future: własne polityki control plane

**Pomysł na później — 2026-11-24. Nie należy do bieżącego zakresu E7.**
Po ustabilizowaniu wbudowanych polityk umożliwić użytkownikowi napisanie własnej
logiki sterowania wagami na podstawie udostępnianej telemetrii i konfiguracji.

- Wejście stanowią dane z jawnymi jednostkami, okresem pomiaru, znacznikami czasu
  i informacją o brakujących lub nieaktualnych obserwacjach. Własna polityka
  korzysta z tych samych źródeł co polityki wbudowane, bez odczytu ukrytego stanu
  backendów, obiektów TCP, kolejek ani przyszłych zdarzeń symulatora.
- Wyjście jest propozycją wag. Właściciel silnika sprawdza ją i lokalnie stosuje
  w LB, respektując dostępność oraz drain. Nowe wagi dotyczą nowych mapowań;
  polityka nie zmienia bezpośrednio stanu świata ani aktywnych połączeń.
- Reużywać granicy obserwacje → polityka → propozycja wag z E7. Wybór sposobu
  dostarczania własnej polityki, języka i środowiska wykonania ustalić później.
  Ten pomysł nie wymaga teraz interpretera, pluginów ani osobnego procesu.
- Umożliwić porównanie własnej polityki z `static`, `threshold` i `feedback`
  na tych samych scenariuszach, seedach i przy tym samym dostępie do informacji.

## Future: adaptery i inne load balancery

**Odłożone — 2026-10-29.** Zachowujemy te pomysły poza aktualnym planem
commitów, bez terminu realizacji. Wrócimy do ich zakresu i podziału
na commity po dalszym rozwoju własnego symulatora. Pomiary referencyjnego
Linux/IPVS z commita 44 pozostają częścią walidacji; nie wymagają wdrażania
poniższych adapterów ani własnego balancera na rzeczywistym stosie.

### Wspólny control plane, kontrakt i adapter symulatora

- **Control plane** zbiera obserwacje, ocenia kondycję backendów i podejmuje
  decyzje dotyczące wag oraz dopuszczania nowego ruchu.
- **Shared contract** określa znaczenie metryk, poleceń, możliwości balancera
  i potwierdzeń zastosowania zmian. Sam wspólny format komunikatów nie wystarczy.
- **Adapter** przekłada obserwacje i decyzje między kontraktem a konkretnym
  balancerem. Kontroler nie zależy od jego wewnętrznych struktur.
- **Adapter naszego symulatora** podłącza jego gotowy model do wspólnego
  kontraktu; obecne DTO frontendu/CLI zachowują własną odpowiedzialność.
- **Data plane** wybiera backend i obsługuje ruch zgodnie z bieżącą konfiguracją.
- **Środowisko eksperymentów** definiuje obciążenia, awarie i degradacje,
  uruchamia scenariusze oraz zbiera wyniki.

Logika kontrolera ma być wspólna dla wszystkich implementacji. Może działać
jako osobny serwis, a w szybkiej symulacji być wykonywana synchronicznie według
czasu wirtualnego. Rozdzielenie logiczne nie wymaga osobnego procesu w każdym
trybie uruchomienia.

Algorytmy wyboru backendu i definicje scenariuszy współdzielimy tam, gdzie ich
znaczenie pozostaje takie samo. Kontrakt powinien rozróżniać czas symulowany
i rzeczywisty oraz uwzględniać możliwości poszczególnych implementacji.

### Własny balancer na rzeczywistym stosie sieciowym

- Balancer działa w przestrzeni użytkownika i korzysta z systemowych socketów TCP.
- Kernel realizuje rzeczywiste zachowanie stosu transportowego, a pomiary
  obejmują koszty programu i integracji z systemem operacyjnym.
- Własna implementacja zapewnia swobodę rozwoju algorytmów, instrumentacji
  i mechanizmów sterowania.
- Ten sam control plane współpracuje z nią przez odpowiedni adapter.
- Wpływ schedulera Go jest tutaj częścią działania rzeczywistego programu,
  a nie zastępczym modelem sieci.

Socketowy TCP proxy i IPVS mają różną semantykę obsługi połączeń. Podczas
porównywania wyników trzeba uwzględnić tę różnicę. Rzeczywisty balancer służy
również do weryfikowania wniosków uzyskanych w symulatorze.

### Adapter do Linux IPVS

- Adapter stosuje decyzje kontrolera w rzeczywistym kernelowym balancerze.
- Wagi i pozostałe wspierane operacje są tłumaczone zgodnie z możliwościami IPVS.
- Logika polityk kontrolera pozostaje wspólna.
- Eksperymenty porównują skuteczność polityk na różnych implementacjach,
  z uwzględnieniem ich odmiennych właściwości.

## Future: niezależne sesje symulacji

**Future Work — poza E9, bez terminu realizacji.** Na razie pozostaje jedna
wspólna symulacja na proces backendu. Ten wariant wielosesyjny należy do
[odłożonej równoległości](#future-work-równoległość-i-komunikacja-między-procesami).

Obecnie wszystkie podłączone frontendy współdzielą `runController`, aktualny
eksperyment i jego konfigurację, status oraz ostatni błąd w `runInteractive()`.
Jeden `Hub` rozsyła wszystkim ten sam snapshot. Polecenie Stop z dowolnej
przeglądarki zatrzymuje wspólny eksperyment.

Docelowo umożliwić uruchamianie wielu niezależnych eksperymentów:

- Dodać menedżer sesji identyfikowanych przez `simulationID`. Każda sesja ma
  własny `runController`, model, konfigurację, status i ostatni błąd.
- Kierować polecenia WebSocket i snapshoty do wybranej sesji. Start i Stop
  dotyczą wyłącznie tej sesji.
- Uruchamiać każdą sesję we własnej gorutynie właściciela, zachowując sekwencyjne
  wykonywanie zdarzeń wewnątrz eksperymentu. Każdy eksperyment ma własny engine,
  czas wirtualny, kolejkę zdarzeń, balancer, łącza, endpointy, liczniki i RNG.

Model jest już tworzony osobno jako `simulation.World`; przebudowy
wymaga przede wszystkim zarządzanie sesjami i kierowanie komunikacji z UI.
Serwer HTTP oraz nadrzędny kontekst procesu mogą pozostać wspólne.

## Historyczny plan topologii — dziewięć ukończonych commitów

**Archiwum zakresu z 2026-10-24, wszystkie punkty wykonane.** Numery 1–9
w tej sekcji oraz w jej podsekcjach odnoszą się wyłącznie do dawnej przebudowy
sieci, topologii i konfiguracji. Nie są numerami aktualnej listy zakresów.
Dalsze zadania i ich status określa tylko
[aktualny plan commitów](#aktualny-plan-commitów--obowiązujący-2026-10-31).

- [x] 1. Model scenariusza, profile/nadpisania, normalizacja i adapter CLI/UI.
- [x] 2. FIFO wyjść LB, gotowość łączy i jednoznaczna własność backlogu.
- [x] 3. Jeden wspólny budżet forwardingu obu kierunków i jego liczniki.
- [x] 4. Wspólne fizyczne wejście do LB: konfiguracja, FIFO, wiring i liczniki.
- [x] 5. Osobne łącza klientów, parametry backendów i rzeczywista projekcja grafu.
- [x] 6. Frontend topologii: dwie strony LB, wspólny RX/TX i grupowanie łączy.
- [x] 7. HTTP validate/start, konfiguracja uruchomienia i biblioteka presetów UI.
- [x] 8. Jeden draft scenariusza, Start HTTP, definicja topologii HTTP i kompaktowe snapshoty WS.
- [x] 9. Import/eksport JSON, błędy walidacji, przykłady i instrukcja.

Status oznacza wdrożenie zakresu w kodzie. Każda zmiana zachowuje działające
uruchomienie. Dawny commit 4 rozdzielono na wspólne wejście i osobne łącza;
pozostałe numery przesunięto. Skończone FIFO przed wspólnym wejściem jest
modelem sieciowym, a nie kernelowym odbiorem. RSS/NAPI/CPU, DRR, okna TCP,
congestion control i adaptacyjne retransmisje pozostają poza tą listą.

Opisy commitów 4–5 poniżej zachowują ich pierwotny zakres. Aktualizacja commita 6
z 2026-10-23 zastąpiła agregator dwoma FIFO przy LB, nadal z jednym fizycznym
odbiornikiem. Obecny kontrakt, pojemności i graf opisuje sekcja 1.8.1.

### Historyczny commit topologii 4: fizyczne wspólne wejście przed handlerami LB

- Rozszerzyć scenariusz i normalizację o osobną konfigurację ingress z 1.8.4.
  Dodać defaults z Go, adapter istniejącego CLI/Start i proste pola formularza.
  Parametry łączy, wejścia i Egress zachowują odrębne znaczenie.
- Wprowadzić agregator i jeden współdzielony `Link` przed LB. Początkowo
  podłączyć do niego obecną wspólną ścieżkę klientów oraz wszystkie powroty
  backendów, zachowując działający dotychczasowy wariant uruchomienia.
- Przepiąć callbacki: dostarczenie z dostępu trafia do ingress, a dopiero
  dostarczenie z ingress wywołuje właściwy handler klienta/backendu w LB.
  Pakiet czekający, odrzucony lub stracony na wejściu nie przechodzi do handlera.
- Wykorzystać FIFO, serializację, travel time i losowość istniejącego `Link`.
  Bez dodatkowej kolejki agregatora, pętli odpytywania i nowych gorutyn.
- Dodać do raportu i obecnego grafu rzeczywisty agregator, jeden ingress
  oraz jego offered/accepted/queued/delivered/lost/drop pakiety i bajty.
  Odrzucenia przed LB i odrzucenia w Egress mają różne miejsca i liczniki.
- Zachować dotychczasowe naliczanie Egress oraz zerowy koszt CPU handlerów.
  Stop usuwa nowe FIFO i jego timery; świeży Start tworzy czysty zasób.

**Sprawdzenie:** dostatecznie długi dopływ większy niż bitrate ingress zapełnia
jego FIFO i powoduje Tail Drop przed LB. Kontrolowany, równomierny dopływ poniżej
limitu działa bez dropów; osobno sprawdzić bursty, które mogą przepełnić FIFO
nawet przy niższej średniej. Ruch klientów i backendów dzieli ten sam zasób.
Zweryfikować queue=0, oba kierunki ruchu, brak bypassu,
czas dostarczenia po dwóch odcinkach, brak podwójnego naliczenia Egress,
granicę czasu oraz powtarzalność. To weryfikacja modelu łączy, nie TCP congestion.

### Historyczny commit topologii 5: osobne łącza endpointów i konfiguracja znormalizowana

**Wdrożone:** `newScenarioSimulation` buduje runtime ze znormalizowanego scenariusza;
CLI i dotychczasowy formularz używają adaptera `newSimulation`. Grupy pozostają
kompaktowe, a klient i jego dwa łącza powstają dopiero w zdarzeniu przybycia.
`simulation_clients.go` obsługuje starty, streamy i spawn; `simulation_network.go`
tworzy kierunkowe łącza klientów/backendów, zawsze przez wspólny ingress i Egress.
Pojemność FIFO wyjścia pochodzi z `FromLoadBalancer.QueueCapacity`, bez drugiego
pola pojemności na LB. Adresy pierwotnych klientów są rezerwowane według ID grup;
spawn rezerwuje kolejne indeksy/adresy i wymaga `groupId` przy wielu grupach.
ID grafu mają osobne przestrzenie `infrastructure/`, `backend/` i `client/`;
ziarna RNG zależą od seedu scenariusza oraz ID zasobu. Graf pokazuje faktycznie
utworzonych klientów i ich własne łącza. Rozbudowa grupowania w UI oraz HTTP/import
scenariuszy pozostają w kolejnych etapach.

**Weryfikacja wdrożenia:** testy Go i `go vet ./...`, TypeScript, lint i build
frontendu przechodzą. Testy obejmują dokładne czasy przybycia i transmisji,
profile/nadpisania, osobne streamy, wspólne limity, spawn, namespace i RNG
niezależny od kolejności tworzenia oraz odczytów snapshotów. Sprawdzono też
produkcyjny WebSocket: Start/Stop/ponowny Start i spawn; 6 klientów oraz 2 backendy
dają 10 węzłów i 17 łączy, 6 ukończonych streamów i 12 300 bajtów payloadu.

- Ujednolicić pojemność FIFO wyjścia: źródłem jest znormalizowane
  `FromLoadBalancer.QueueCapacity` danego endpointu, dziedziczone z defaults,
  profilu i nadpisania. Usunąć redundantne `LoadBalancer.QueueCapacity`;
  kolejka nadal należy do Egress, bez drugiego bufora w Link.
- Tworzyć własne dwa kierunki dla każdego klienta wraz z jego przybyciem.
  Dostępy klientów i powroty backendów kończą się w agregatorze z commita 4;
  żadna nowa ścieżka do LB nie omija wspólnego wejścia.
- Używać znormalizowanych konfiguracji grup, indywidualnych nadpisań i backendów
  do budowy runtime. Zachować różne prędkości, kolejki, travel time i straty.
  Uwzględnić także przypisany stream i moment startu danego klienta.
- Grupy pozostają kompaktowe do momentu tworzenia klientów. Stabilne ID oraz
  źródła RNG wynikają ze scenariusza i zasobu; odczyty metryk nie zmieniają losowań.
- Zapewnić osobną przestrzeń nazw infrastruktury i endpointów w grafie.
  Dowolne ID grup/backendów nie mogą kolidować z obecnymi `upstream`, `clients`
  ani `lb`; wewnętrzne ID grafu należy odróżnić od identyfikatorów wejściowych.
- Zachować jedno `Output` i FIFO na każde wyjście do klienta/backendu oraz jeden
  wspólny pacer. Runtime spawn korzysta z ustalonej grupy/profilu, zamiast jednej
  globalnej prędkości; niejednoznaczny wybór grupy wymaga jawnego wskazania.
- Zbudować graf z faktycznie utworzonych zasobów: niezależne dostępy, powroty,
  agregator i jeden wspólny ingress. Parametry i liczniki każdego łącza są własne.
  Dotychczasowe proste CLI/formularz działają przez adapter jednego scenariusza.

**Sprawdzenie:** różne profile klientów/backendów zmieniają czasy ich transmisji;
wspólny limit wejścia i budżet Egress nadal ograniczają sumę odpowiednich ścieżek.
Sprawdzić starty rozłożone w czasie, nadpisania, spawn, stabilne ID/RNG i czysty
nowy run. Konfiguracja 100 × 100 Mbit/s oznacza niezależne dostępy, nie obietnicę
rzeczywistego dopływu 10 Gbit/s z obecnego generatora stop-and-wait.

### Historyczny commit topologii 6: czytelna topologia i telemetria we frontendzie

**Wdrożone:** `grouping.ts` buduje osobną reprezentację do rysowania z surowego
grafu. Klienci są grupowani po `groupId`, a strzałki łączone wyłącznie przy
zgodnych końcach w widoku i wszystkich czterech parametrach łącza. Etykieta
`100 × 100 Mbit/s` opisuje niezależne łącza; pojedynczy wspólny ingress nie jest
powielany. Wybór klienta lub fizycznego łącza odsłania jego ścieżki, pozostawiając
resztę grupy zwiniętą. Grupy można też rozwijać i zwijać ręcznie. Pełne zasoby
pozostają wyszukiwalne mimo limitów rysowania; inspector ogranicza listy członków.

`use-topology-view.ts` łączy grupowanie z wyborem fizycznych i syntetycznych zasobów.
`topology-search.tsx` zachowuje wpisywany tekst również wtedy, gdy grupa rośnie.
Layout pomija zmiany samych liczników i zachowuje wspólne wejście oraz wybraną
strzałkę przy limitach grafu. Węzeł LB pokazuje osobno limit ingress i forwardingu.
`telemetry.ts` rozdziela liczniki dostępu, wspólnego wejścia i wyjść na podstawie
rodzajów endpointów, bez stałych ID. `topology-limits.tsx` oraz osobne szczegóły
grup/łączy pokazują kolejki, aktywne transmisje, podróżujące i dostarczone pakiety,
Tail Drop oraz losowe straty. Przepustowości opisują skonfigurowane limity;
zmierzonych szybkości nie dodano. Opisy wyjaśniają czasy transmisji/podróży,
własność kolejek oraz ograniczenia obecnego transportu.

**Weryfikacja pierwotnego wdrożenia (przed zmianą dwóch stron RX):** 23 testy
`npm test`, TypeScript, lint i build przechodzą.
Testy przeglądarkowe objęły mały graf, 2000 klientów, rozwijanie/zwijanie,
wybór pojedynczego członka, różne prędkości backendów w fixture widoku,
rzeczywiste przeciążenie ingress oraz osobno Egress, zamrożony koniec, Stop,
reconnect i zachowanie draftu po zmianie strony. Sprawdzono również zachowanie
zapytania przy rosnącej grupie (2 → 5 członków), bezpośrednie połączenie z WS,
oba limity na węźle LB i widok telefonu 390 px bez poziomego overflow.

**Weryfikacja aktualizacji 2026-10-23:** `go test ./...`, `go vet ./...`,
29 testów frontendu, TypeScript, lint i build przechodzą. Testy sieci sprawdzają
wspólną serializację, kolejność przyjęć, niezależne pojemności 0/1, straty,
nakładanie podróży, seed i zamrożony koniec. Integracja z prawdziwym modelem TCP
potwierdza, że odpowiedź backendu czeka na ten sam odbiornik i nie podwaja bitrate.
Przeglądarka: 3 klientów/2 backendy daje 6 węzłów i 10 strzałek; 2000 klientów
daje 2003/4004, a zwinięty widok 4/6. Przy przeciążeniu wejścia 8 kbit/s i
pojemności 1 klientom odrzucono 1998 pakietów, podczas gdy backendy przyjęły
odpowiedzi do własnego FIFO bez dropów. Sprawdzono wybór klienta/łącza,
rozwijanie grup, dwa liczniki kolejek, Stop, reconnect, zachowanie draftu
i telefon 390 px bez poziomego overflow. Konsola bez błędów.

- Aktualizacja 2026-10-23: agregator zastąpiony widokiem dwóch stron LB.
  Dwa FIFO dzielą wspólny odbiornik; szczegóły w 1.8.1. Grupowanie nadal
  opisuje niezależne łącza, np. „100 × 100 Mbit/s”.
- Udostępnić wybór pojedynczego łącza/klienta lub grupy bez mnożenia wizualnie
  wspólnego ingress. Zachować filtrowanie, stabilny layout i możliwość rozbudowy.
- W inspektorze rozdzielić limity dostępów, limit wspólnego wejścia oraz budżet
  Egress. Rozróżnić pakiety oczekujące, dostarczone i odrzucone według miejsca.
- Jeżeli prezentujemy szybkości zmierzone, obliczać je z przyrostów liczników
  w jawnym oknie czasu wirtualnego; limit skonfigurowany pozostaje osobną wartością.
- Dodać intuicyjne opisy dwóch FIFO wejścia, kosztu serializacji i modelu transportu.
  Zaznaczyć stop-and-wait, stałe timeouty i brak CC/kernelowego RX; nie prezentować
  obecnych wyników strat jako przewidywania zachowania rzeczywistego TCP.

**Sprawdzenie:** mały graf i duża zagregowana grupa, różne prędkości backendów,
drop przed LB i osobno w Egress, zakończony run, Stop, reconnect i zmiana strony.

### Historyczny commit topologii 7: HTTP dla dokumentu scenariusza

**Wdrożone 2026-10-23:** `http.ScenarioService` łączy API z dotychczasowym
właścicielem modelu przez `simulationControl`. HTTP i WS mają wspólną rezerwację
Start, a sprawdzony scenariusz czeka w osobnej kolejce starts; komendy runtime
pozostają w commands. Kontekst zaakceptowanej symulacji pochodzi z serwisu,
a nie z requestu. Handler HTTP nie tworzy silnika ani endpointów.

Endpointy: `GET /api/scenarios/defaults`, `POST /api/scenarios/validate`,
`POST /api/simulations`, `GET /api/simulations/current`. POST przyjmuje bezpośrednio
dokument scenariusza, maksymalnie 2 MiB. Walidacja i Start używają tej samej
normalizacji. Start zwraca 202 z `runId`; Current podaje status oraz początkowy
dokument także po końcu/błędzie. Stop usuwa record, a brak przebiegu daje 404.
Nie powtarzamy pełnego dokumentu w snapshotach; `simulation.runId` koreluje je
z HTTP. Aktualna zmiana algorytmu/spawn pozostają w stanie runtime, bez
przepisywania dokumentu startowego.

`scenario.EncodeDocument` i `DecodeDocument` pilnują granicy JS/Go. Bezpieczne
integery są liczbami JSON, większe wartości stringami dziesiętnymi. Odrzucamy
niebezpieczne niecytowane liczby, ułamki/wykładniki integerów, nieznane lub
powtórzone pola, nadmiarowe dokumenty i null dla wymaganych wartości. Wewnętrzne
typy Go oraz normalizacja pozostają natywne; pointer null oznacza brak patcha.

Na życzenie użytkownika część przykładów przesunięto przed import plików:
`visualizer/src/scenarios/presets.ts` zawiera cztery rozszerzalne fabryki:
różne szybkości grup klientów, różne szybkości backendów, wąski RX i wąski TX.
Każda buduje nowy dokument na defaults pobranych z Go. Ówczesne UI: Choose →
Validate and load preset → przegląd/edycja formularza → Start simulation,
bez automatycznego Start. Parametry przykładów: 180 s
wirtualnych, speed 1, 1 GiB/klienta; liczby klientów 16/16/32/32, dwa backendy.
Dokładna konfiguracja runu jest rozwijana osobno. Spawn pozwala wybrać grupę.
Jeden Start korzysta ze wspólnego guardu UI; draft zachowuje się po zmianie
strony i reconnect. Wspólny draft jest wdrożoną częścią etapu 8;
import/eksport pozostaje etapem 9.

- Dodać validate, start i pobieranie konfiguracji aktywnego uruchomienia.
  Wszystkie ścieżki używają tej samej normalizacji, wraz z ingress i profilami.
- Start przekazuje zatwierdzony scenariusz do obecnego właściciela symulacji;
  handler HTTP nie tworzy ani nie zmienia modeli poza tą ścieżką.
- Zachować jedną globalną symulację, kontrolę Start/Stop i czytelne błędy.
  Czas życia requestu nie ogranicza czasu życia poprawnie uruchomionej symulacji.
- Rozdzielić dokument scenariusza, konfigurację uruchomienia i snapshot.
  Zastosować jawne jednostki oraz bezstratną reprezentację dużych liczb.

**Sprawdzenie:** te same defaults i nadpisania w walidacji oraz runtime, odrzucenie
błędnych profili/ingress przed Start, równoczesne Start, Stop oraz pobranie
konfiguracji po ponownym połączeniu. Dotychczasowy sposób uruchomienia pozostaje
działający do przełączenia formularza w kolejnym commicie.

**Weryfikacja wdrożenia:** `go test ./...` i `go vet ./...` przechodzą.
Testy HTTP obejmują dokumenty ponad limit WS 64 KiB, granicę 2 MiB, statusy
błędów, CORS i dokładne int64/uint64. Integracja z właścicielem i rzeczywistym
HTTP/WS sprawdza profile w runtime, 16 jednoczesnych rezerwacji, Stop, niezależny
kontekst przebiegu i stary Start formularza. Frontend ma 41 testów; TypeScript,
lint i build przechodzą. Wszystkie cztery fabryki przeszły walidację z rzeczywistymi
defaults Go, a presety były uruchomione z UI i zweryfikowane w topologii.
Spawn do grupy slow-clients zachowuje jej 10 Mbit/s. Zmiana algorytmu aktualizuje
stan live, pozostawiając początkowy dokument bez zmian.
Pełny reload odtwarza identyczny dokument przez HTTP; reconnect zachowuje draft
formularza oraz wybrany i sprawdzony preset. Sterowanie czeka na świeży snapshot.
Sprawdzono telefon 390 px bez poziomego overflow i Stop: idle, czas 0, pusty graf,
Current 404. Przeglądarka nie zgłasza błędów JS; brak Current w idle daje oczekiwane 404.

### Historyczny commit topologii 8: wspólny draft, Start HTTP i kompaktowe snapshoty

**Wdrożona część: draft i Start.** `ExperimentSetup` przechowuje natywny
scenariusz i tekst widocznych pól, niezależnie od aktywnego przebiegu. Udana
walidacja presetu podmienia cały draft i formularz; błąd zachowuje poprzedni.
Podczas walidacji pola i Start są zablokowane. Niepoprawne widoczne pole blokuje
Start, zamiast uruchamiać poprzednią poprawną wartość.

`scenarios/draft.ts` zmienia wyłącznie wybrane ustawienie. Pola linków i strumienia
edytują defaults, zachowując profile oraz nadpisania grup i klientów. Liczba
klientów jest sumą grup; jawna zmiana rozdziela nową sumę proporcjonalnie,
z deterministycznym przydziałem reszty. Liczebności grup są widoczne. Zmniejszenie
unieważniające indeks jawnego override jest odrzucane. Zmiana liczby backendów
zachowuje istniejący prefiks konfiguracji, a nowe backendy dziedziczą defaults.
Czas przeliczamy dokładnie do nanosekund, a int64/uint64 zachowują wszystkie cyfry.

Jeden przycisk Start simulation wysyła pełny dokument przez HTTP. Frontend nie
wysyła już Start przez WS; backend zachowuje tę ścieżkę dla zgodności. Stop,
przejście między stronami i reconnect nie nadpisują roboczego scenariusza.
**Wdrożona część: kompaktowe snapshoty i osobny graf strukturalny.**

`GET /api/simulations/current/topology` zwraca ostatnią opublikowaną definicję
grafu: identyfikatory i opisy węzłów, klucze połączeń klientów, opisy metryk,
parametry łączy, pojemności kolejek oraz tożsamość backendów. Właściciel modelu
buduje ją po zmianie zasobów i zapisuje gotowy JSON przed publikacją metryk.
Osobny atomowy cache nie wymaga od HTTP dostępu do modelu ani blokady sterowania.
Zachowujemy tylko najnowszą definicję; po zakończeniu jest dostępna do Stop.

WS `type: simulationSnapshot`, `version: 1` przesyła pełną próbkę wartości:
status, czas, algorytm, liczniki backendów, identyfikatory przypisanych klientów,
metryki węzłów i TX/RX oraz stan łączy i wejść. Opisy, adresy, parametry łączy
i `simulation.config` nie są powtarzane. Klucze połączeń są rozwiązywane po ID
z definicji HTTP. Pomijanie klatek nie wymaga odtwarzania łańcucha delt.

Para `runId` i `topology.revision` jednoznacznie wiąże próbkę z definicją.
Rewizja jest stringiem dziesiętnym; zmienia się przy dodaniu klienta lub zmianie
zestawu backendów/łączy, a nie przy licznikach, zamknięciu połączenia czy zmianie
algorytmu. Frontend łączy wyłącznie zgodne pary, scala oczekujące żądania HTTP
i zachowuje ostatni zgodny widok podczas aktualizacji tego samego przebiegu.
Nowy przebieg i Stop usuwają poprzedni graf. Reconnect unieważnia cache także
wtedy, gdy restart backendu ponownie nada ten sam numer runu. Błąd pobrania ma
Retry topology; bieżący status i Stop działają niezależnie od pobrania grafu.

Weryfikacja komunikacji: `go test ./...`, `go vet ./...`, 66 testów frontendu,
TypeScript, lint i build przechodzą. Testy obejmują zgodność z dotychczasową
projekcją, brak wpływu odczytów na model, rewizje, opóźnione odpowiedzi, reconnect,
Stop, Spawn, odroczone tworzenie klientów i odrzucanie niezgodnych zasobów.
Pomiar JSON bez kompresji dla 2000 aktywnych klientów przy 100 ms: 3 790 079 B
starej klatki → 1 730 760 B nowej (54,33% mniej). Definicja HTTP: 2 411 176 B.
Dla jednej stałej rewizji i 100 próbek wraz z definicją daje to 53,70% mniej danych.
Przeglądarka: stabilna rewizja nie powoduje kolejnych GET po każdej próbce;
Spawn wywołał jedno dodatkowe pobranie. Potwierdzono dashboard i TX/RX,
Stop i pusty graf, reconnect, Retry po 503 oraz odrzucenie odpowiedzi starego
runu opóźnionej o 1800 ms po rozpoczęciu nowego. Draft pozostał zachowany,
a widok 390 px nie miał poziomego overflow. Konsola bez błędów JS.

Weryfikacja pierwszej części objęła 55 testów frontendu, TypeScript, lint i build.
Testy adaptera obejmują zachowanie profili i nadpisań, nanosekundy,
pełne int64/uint64, proporcje grup oraz odmowę usunięcia jawnego override.
W przeglądarce sprawdzono wczytanie presetu do wszystkich pól, blokadę pól
i Start podczas walidacji, zachowanie draftu po błędzie walidacji oraz jeden
Start HTTP z zachowanymi grupami i profilami po ręcznej edycji.
Dodatkowo: niepoprawne widoczne pole blokuje Start; nieuruchomiony draft
przetrwał Stop, zmianę strony i reconnect. Telefon 390 px bez poziomego overflow.

- Utrzymywać jeden wersjonowany dokument scenariusza jako draft UI. Formularz
  edytuje ten dokument, zachowując szczegółowe profile i nadpisania.
- Przełączyć Start na HTTP oraz wspólną walidację. Oddzielić edytowany draft
  od konfiguracji aktywnego runu; spóźniona walidacja nie nadpisuje nowszej edycji.
- Pozostawić WS do małych komend runtime i snapshotów. Pełna konfiguracja/graf
  strukturalny mają referencję uruchomienia i są pobierane osobno od liczników.
- Reconnect odtwarza aktywne uruchomienie i jego konfigurację. Stop czyści model,
  zachowując draft do następnego Start. Jednostki UI są jawnie przeliczane.

**Sprawdzenie:** edycja prostego pola zachowuje zaawansowane ustawienia, Start
używa sprawdzonego dokumentu, reconnect/Stop działają, a duża konfiguracja nie
jest powtarzana w każdej próbce ani ograniczona rozmiarem komendy WS.

### Historyczny commit topologii 9: import/eksport i przykłady eksperymentów

**Wdrożono (2026-10-24):** panel Scenario files korzysta ze wspólnego draftu.
Import wysyła surowy tekst do walidatora, zachowując tokeny liczb i duplikaty
do sprawdzenia przez Go. Limit pliku to 2 MiB UTF-8; błąd pozostawia dokument,
pola i poprzedni wynik walidacji. Odczyt pliku i walidacja blokują równoległe
edycje/Start, a anulowana odpowiedź nie jest stosowana.

Eksport zapisuje pełny natywny dokument, po walidacji nowych edycji. Zachowuje
profile, grupy, jawne zera, nadpisania i dokładne liczby; gdy pretty JSON jest
za duży, używa kompaktowego zapisu mieszczącego się w limicie ponownego importu.
Backend validate zwraca dodatkowe `resolved`, kodowane tym samym precyzyjnym
codec i bez ekspansji grup klientów. Native scenario jest formatem Start/plików,
a Effective configuration służy do podglądu rozwiązanych ustawień.

`examples/scenarios/` zawiera obecnie 18 przykładów odpowiadających presetom
i dodatkowy z kierunkowymi ustawieniami oraz nadpisaniem jednego klienta. README wyjaśnia
jednostki, odtwarzanie scenariusza, zakres liczników i ograniczenia stop-and-wait.
Testy sprawdzają round-trip pełnej konfiguracji i identyczny wynik krótkich
przebiegów wirtualnych dla wszystkich przykładów; wall time nie jest porównywany.

Pierwotna weryfikacja etapu 9: `go test ./...`, `go vet ./...`, 78 testów frontendu, TypeScript,
lint i produkcyjny build przechodzą. Wszystkie sześć plików ma HTTP 200 przy
walidacji; pięć odpowiada dokładnie fabrykom presetów z aktualnymi Go defaults.
Przeglądarka potwierdziła import/eksport/reimport profili i nadpisań, zachowanie
int64 min/uint64 max również przez Start i GET current, błędne pliki bez utraty
draftu, brak POST dla >2 MiB oraz blokady podczas opóźnionej walidacji.
Krótkie Start/Stop, zachowanie draftu po nawigacji i widok 390 px bez overflow
przechodzą; konsola bez błędów JS.

**Rozbudowa biblioteki po etapie 9:** 12 dodatkowych scenariuszy, łącznie 17,
w 7 kategoriach. UI ma wyszukiwanie i paginację po 6 kart; filtry zachowują
wybranego kandydata i draft. Oryginalne pięć fabryk zachowuje parametry i kolejność.
Nowe fabryki w `visualizer/src/scenarios/presets/` mają jawny, powtarzalny punkt
wyjścia: 180 s wirtualnych, speed 1, seed 1, zwykle 1 GiB na klienta.

Scenariusze obejmują asymetrię kierunków, różne travel time, wolne ACK backend→LB,
straty uplinków, utratę całej jednej gałęzi LB→backend, małe kolejki i ingress
bez bufora, fale klientów (w tym grupę poza horyzontem), krótkie/puste/długie
streamy, losowy routing z dokładnym seedem oraz brak klientów lub backendów.
Blackhole oznacza stratę na łączu, nie model health/failover.

Weryfikacja rozszerzenia: 91 testów frontendu, TypeScript, lint i build;
`go test ./...` i `go vet ./...`. Wszystkie 17 dokumentów ma HTTP 200;
pliki JSON są zgodne z katalogiem i przechodzą round-trip oraz krótkie przebiegi.
Testy zachowania sprawdzają rzeczywiste straty i dodatkowe próby, ograniczenie
fizycznego ACK return, osobne wyniki zdrowej/blackholed gałęzi, fale i granice
0/1/1024/1025 B. Dla równoczesnych 64 SYN kolejka ingress 2 daje 61 dropów,
a kolejka 0 — 63, przed końcem pierwszej wspólnej transmisji.

Przeglądarka: wszystkie 17 presetów wybrano, zwalidowano i wczytano do Native,
Effective i formularza bez autoStart. Paginacja 6/6/5, wszystkie 7 kategorii,
wyszukiwanie, puste wyniki i zachowanie kandydata po filtrach działają.
Krótkie rzeczywiste przebiegi idle/no-backends/tiny-queues/seeded-random kończą
się poprawnie i dają Stop/clear. Mobile 390 px bez overflow; brak błędów JS.

**Dodatkowy preset Absolute simulator limits:** przypięty na początku pierwszej
strony, 50 000 klientów i 100 backendów. Klient 10 TB/s, backend 100 TB/s,
wspólny ingress i Egress LB po 10 PB/s, czyli dokładne stringi
`"80000000000000000"` bit/s. Speed 0, czas trwania i snapshot co 1 ms czasu wirtualnego,
seed 1, 1 GiB na klienta, limit 20 mln zdarzeń, kolejki endpointów 4096,
każdy FIFO ingress 131072. Brak travel time, strat i przerw. Tak duże bitrate
osiągają minimum transmisji 1 ns. Backend nadal ma backlog 100 półotwartych
połączeń: 50 tys. utworzonych endpointów nie oznacza tylu zestawionych streamów.
Scenariusz obciąża tworzenie endpointów, DES, telemetrię i aktualny frontend.
Pełny dokument jest walidowany i przechodzi exact round-trip; automatyczny
runtime smoke ogranicza wyłącznie odłączoną kopię do 128 klientów, zachowując
100 backendów, żeby zwykłe testy nie wykonywały pełnego stress runu.

Weryfikacja: 93 testy frontendu, TypeScript, lint/build, `go test ./...` i vet
przechodzą. W przeglądarce potwierdzono pierwszy preset pierwszej strony,
50k/100 oraz obie dokładne wartości LB w Native/Effective i formularzu.
Jeden pełny przebieg z normalnym UI zakończył się poprawnie: 50 101 węzłów,
100 200 łączy, 50 000 utworzonych klientów, 6 589 988 zdarzeń i 999 999 pakietów LB,
bez strat na łączach/ingress. Backend wall time 2,6931041 s (pojedynczy smoke,
nie seria benchmarkowa). Zestawiono 10 000 połączeń; 50 000 rekordów routingu
nie oznacza tylu established. Wynik wyświetlił się w DOM; Stop usunął model
i metryki, zachowując draft. Artefakt: `simulator/bin/limits-preset-smoke/result.json`.

- Dodać import JSON do tego samego draftu oraz eksport dokumentu scenariusza.
  Niepoprawny plik zachowuje poprzedni draft; import sam nie uruchamia modelu.
- Pokazać ścieżki błędnych pól i efektywną konfigurację po normalizacji.
  Zachować profile, nadpisania, jednostki i duże liczby bez utraty precyzji.
- Udostępnić przykłady jako pliki JSON, wykorzystując bibliotekę z commita 7:
  heterogeniczni klienci, wolny backend, wspólne wąskie wejście i wąski Egress.
  Dobierać obciążenie na podstawie rzeczywistego generatora,
  zamiast zakładać nasycenie z samej sumy bitrate łączy.
- Opisać odtwarzanie scenariusza, seed/model version, miejsca strat i interpretację
  liczników. Wyraźnie oddzielić poprawność modelu kolejek od zgodności z realnym TCP.

**Sprawdzenie:** eksport → import → normalizacja zachowuje scenariusz i wynik
wirtualny; błędne lub za duże dokumenty dają czytelne błędy, bez utraty draftu
i bez samoczynnego Start. Weryfikacja nie obejmuje zgodności z kernelem ani CC.

## Najbliższe ustalenia

Dalszą kolejność i następny niewykonany punkt odczytujemy z
[aktualnego planu commitów](#aktualny-plan-commitów--obowiązujący-2026-10-31).
Ta sekcja nie utrzymuje drugiej listy priorytetów.

Przy realizacji zachować zakres L4 z TCP bez aplikacji, wymagania ataków,
odłożenie RSS/NAPI oraz różnicę między domyślnym FIFO a wdrożonym DRR/WFQ per przepływ.
Szczegóły osi czasu i chaosu są w 1.8.6, a reguły kalibracji i walidacji w 1.15.
Po rozszerzeniach TCP-WS, TCP-PRR i LB-NIC, BBR, polityce kolejki (36)
oraz bloku SYN flood i ochrony (37–41),
przed ns-3 (42), sprawdzić granice
wydzielonego TCP, następnie przeprowadzić review autora oraz poprawki
i uzupełnienie testów zgodnie z końcowym TODO.

## Luźny pomysł na przyszłość: mini język polityk TX

**Wielkie być może, niski priorytet — 2026-10-25.** Rozważyć mały interpretowany
język do definiowania własnej polityki nadawania z interfejsu: klasyfikacji
pakietów, wyboru kolejki/przepływu, priorytetów i wag. Pozwoliłoby to porównywać
własne reguły TX z gotowymi politykami bez zmieniania kodu silnika za każdym razem.
Reguły nadal respektowałyby czas wirtualny, dostępność łączy i budżety zasobów.

To pomysł badawczy, bez ustalonej składni, interfejsu ani zobowiązania do
implementacji. Ewentualne wykonanie tych samych reguł w prawdziwym Linuxie
wymagałoby osobnej integracji z qdisc; sam interpreter symulatora jej nie zapewnia.

## Optymalizacja powiadomień gotowości łączy — wdrożona 2026-12-01

Poprzednio zakończenie transmisji wywoływało `onReady → markReady → dispatch`.
Łącze przechowuje teraz jawnego właściciela kolejki (`Output` albo `Ingress`)
i wywołuje jego `linkReady`. Nie tworzymy callbacków gotowości dla każdego
wyjścia. Adapter callbackowy pozostaje wyłącznie w testach.

Puste wyjście pomija `markReady` i `dispatch` tylko wtedy, gdy nie ma gotowego
ruchu ani rozliczeń oczekiwania na budżet lub wakeupu. Ingress nadal rozlicza
każde zakończenie przed uruchomieniem kolejnego pakietu. Nie grupujemy zdarzeń
i nie zmieniamy czasów ani kolejności. Porównanie całej ścieżki zachowano w
[raporcie scope 3–4](../.repo-backups/benchmarks-history-2026-12-03/scope34-2026-12-01/REPORT.md).

## Pomiar referencyjny wydajności E2E — 2026-10-24

Nowsza seria z 2026-10-31 dla sliding window, RTT/RTO i podstawowego Reno jest
w [perf-results.md](../perf-results.md): dziewięć konfiguracji CLI oraz osobny
pomiar HTTP/WS, z profilami i skryptami do porównań po kolejnych mechanizmach.
Poniższy historyczny wynik dotyczy stop-and-wait i innej granicy pomiaru.

Punkt odniesienia dla późniejszych optymalizacji i opisu w artykule. Wykonano
1 przebieg rozgrzewkowy oraz **10 mierzonych przebiegów** presetu
`Simulator throughput`, przez zwykły przycisk Start we frontendzie.
Każdy Start tworzył nowy model; proces backendu i sesja przeglądarki były wspólne.
Zachowano wszystkie wyniki, bez odrzucania najwolniejszych przebiegów.

**Środowisko:** Ryzen 9 9950X3D, 16 rdzeni / 32 procesory logiczne, 61,61 GiB RAM
widoczne dla OS; Windows 10 Home 22H2 x64, build 19045.6466. Go 1.23.2,
`windows/amd64`, `GOAMD64=v1`, zwykłe `go build`, domyślne ustawienia runtime.
Natywnie, bez Dockera, profilowania i race detectora. Node 24.14.1, produkcyjny
build Vite 6.3.5 przez preview; Chromium 155.0.8059.85, 1600×1000, DPR 1.
Aktywna karta Simulation, bez grafu Topology; jeden WS, HTTP/WS po loopback.
Zasilanie Zrównoważone, bez przypinania CPU i izolacji obciążenia systemu.
HEAD `c72722307a52cf10ddac08885c0b1ada2a8dcc1b` z niezatwierdzonymi zmianami;
pełne hashe backendu i źródeł są w artefaktach, więc identyfikacja nie opiera się
wyłącznie na tym commicie.

**Model:** sekwencyjny DES z globalnym heapem, kolejność według czasu i ID.
Jedna gorutyna wykonuje cały model; I/O i runtime mają inne gorutyny.
TCP stop-and-wait: jeden niepotwierdzony segment na klienta, 1024 B danych
i 40 B nagłówków. Backend generuje ACK, bez kosztu aplikacji. Brak cwnd/rwnd,
congestion control i modelu RSS/NAPI/CPU. Payload jest licznikiem/metadanymi,
bez kopiowania bufora 1 GiB. Osobne łącza obu kierunków dla każdego klienta
i backendu: 56 węzłów, 110 skierowanych łączy. Przed LB dwie FIFO
(klienci/backendy) i wspólny ingress; za LB FIFO per wyjście i wspólny budżet
Egress wybierający najstarszą gotową głowę. Round-robin przy nowych połączeniach,
potem stałe przypisanie. Transmisje i ACK to zdarzenia, bez gorutyn per łącze.

**Config:** 50 klientów po 10 TB/s, 5 backendów po 100 TB/s, wejście i wyjście
LB po 1 PB/s (jednostki dziesiętne). Kolejki 4096, zerowe travel time/loss/przerwy,
seed 1, speed 0, 1 GiB na klienta, max events 50 mln. Koniec po 5 ms wirtualnych,
snapshot co 50 µs. Bitrate sprowadza transmisję do minimum **1 ns** silnika;
klienci nie kończą całego payloadu przed horyzontem.

**Pomiar:** backend (`wallTimeSeconds`) obejmuje konstrukcję modelu, DES
i początkowe/okresowe snapshoty; bez walidacji, końcowego raportu i ramki finished.
Pakiet LB liczy się raz przy starcie transmisji wyjściowej, również ACK/control/retry.
UI E2E mierzy `performance.now()` od kliknięcia Start do zgodnego statusu finished
i pięciu końcowych metryk w DOM, z walidacją, HTTP/WS i aktualizacją React.
To granica aktualizacji DOM, nie fizycznego paint. Instrumentacja odczytuje
końcowy WS i MutationObserver; brak pollingu i screenshotów podczas przebiegu.

| Przebieg | Backend [s] | Pakiety LB/s backendu | Zdarzenia/s backendu | UI E2E do DOM [s] |
| --- | ---: | ---: | ---: | ---: |
| 1 | 6,310 | 792 351 | 5 150 305 | 6,352 |
| 2 | 6,287 | 795 285 | 5 169 377 | 6,324 |
| 3 | 6,116 | 817 547 | 5 314 078 | 6,142 |
| 4 | 6,388 | 782 714 | 5 087 665 | 6,424 |
| 5 | 6,418 | 779 080 | 5 064 041 | 6,449 |
| 6 | 6,309 | 792 505 | 5 151 307 | 6,335 |
| 7 | 6,338 | 788 942 | 5 128 146 | 6,365 |
| 8 | 6,473 | 772 496 | 5 021 247 | 6,501 |
| 9 | 6,355 | 786 763 | 5 113 984 | 6,379 |
| 10 | 6,401 | 781 170 | 5 077 628 | 6,431 |

Każdy przebieg: **32 500 138 zdarzeń, 4 999 999 pakietów LB, zero dropów i strat**.
Końcowe modele były identyczne po pominięciu run ID i metryk czasu rzeczywistego.
Przebieg rozgrzewkowy (`run-1`, backend 6,1658841 s) jest zapisany osobno;
tabela obejmuje `run-2`–`run-11`.

- Średnia arytmetyczna backendu: **788 885 pakietów LB/s**, mediana **787 853**,
  SD próbki **12 268** (`n−1`), zakres **772 496–817 547**; **5 127 778 zdarzeń/s**.
- Średni czas: backend **6,3394 s**, UI do DOM **6,3702 s**.
- Iloraz sum dla 49 999 990 pakietów: backend **788 716 pakietów/s**
  (63,3941261 s), UI E2E **784 911 pakietów/s** (63,7015 s).

Dodatkowy rAF opóźniał się do 0,9135 s po zmianie DOM; zachowano go osobno
w danych surowych, poza granicą E2E. To lokalny punkt odniesienia dla tego
scenariusza, obecnego DES i telemetrii, bez rzeczywistego stosu TCP kernela.

Ignorowane przez Git artefakty w
`simulator/bin/benchmarks/2026-10-24-simulator-throughput-10-runs/`:
[wyniki i metodologia](../simulator/bin/benchmarks/2026-10-24-simulator-throughput-10-runs/results.json),
[dokładny config](../simulator/bin/benchmarks/2026-10-24-simulator-throughput-10-runs/accepted-scenario.json),
11 końcowych ramek WS, dane maszyny, hashe źródeł i `summary.json`.
Odtworzenie statystyk:
`node simulator/bin/benchmarks/2026-10-24-simulator-throughput-10-runs/analyze.mjs`.

## Organizacja testów i przyszłe pomiary wydajności — 2026-10-31

Przyjęto układ hybrydowy dopasowany do pakietów Go. Testy publicznego API
przenosimy do `tests/behavior/unit/` danego komponentu; testy współpracy
komponentów przez publiczne granice do `simulator/tests/behavior/integration/`.
Testy wymagające prywatnego stanu oraz powiązane z nimi wspólne fixture'y
pozostają przy implementacji. Nie eksportujemy wnętrza modelu tylko po to,
żeby przenieść test do innego katalogu. Testy prywatnego okablowania `main`
również pozostają przy kodzie aplikacji.

Frontend ma `visualizer/tests/behavior/unit/` i
`visualizer/tests/behavior/integration/`; współdzielone fixture'y pozostają
w `visualizer/tests/`. Testy poprawności raportowania szybkości są testami
zachowania. Nie zaliczamy ich do benchmarków. Każdy istniejący katalog `tests`
ma przygotowane `behavior/integration/` oraz `performance/`; puste katalogi
zawierają `.gitkeep`, żeby zachować je w Git. Refaktor nie zmienia logiki
symulacji ani jej publicznego API.

**Benchmarki E9 (zakresy 46–47), po wdrożeniu uzgodnionej funkcjonalności:**

- Uzupełnić przygotowane `tests/performance/` rzeczywistymi benchmarkami
  komponentów, gdy rozpoczniemy optymalizację. Nie wymaga to wydzielenia prywatnych
  mikrobenchmarków do innego pakietu za cenę ujawnienia implementacji.
- Przygotować powtarzalne pełne przebiegi jako punkt odniesienia: te same
  scenariusze, seedy, granice pomiaru i opis aktywnych mechanizmów TCP.
  Śledzić czas wykonania, pakiety i zdarzenia na sekundę oraz zużycie pamięci.
- Zachowywać historyczne wyniki, żeby po funkcjonalnej zmianie lub optymalizacji
  wskazać jej wpływ na wydajność. Porównywać też ilość wykonanej pracy,
  potwierdzony payload i wynik symulacji; zmiana TCP może wygenerować więcej
  ruchu w tym samym czasie wirtualnym, więc sam czas pełnego przebiegu
  nie określa kosztu przetwarzania jednego pakietu.

## TODO: audyt granic klienta i TCP, review autora oraz testy przed ns-3

**Status — 2026-12-05:** the agent work for stages 1–9 has implemented and reviewed
the mechanisms, added focused tests, checked default-run parity and updated the
current profile documentation. This does not complete the user's manual review
or the deferred scientific-validation stage.

- [x] Agent correctness/quality/final reviews of transport, queue scheduling,
  forwarding and resource ownership, with regression fixes and test coverage.
- [x] Defaults/fallback audit: scaling off, classic recovery, NAT/shared/FIFO;
  peer-declined WS/SACK handling; rejected unsupported PRR/BBR combinations;
  fixed sojourn AQM, equal TX weights and per-interface fairness scope.
- [ ] The user performs the final detailed manual review of the codebase:
  responsibility boundaries, semantics, names, comments, test coverage,
  formatting and readability. Agent reviews do not replace this step.
- [ ] Apply any agreed fixes from that user review and rerun relevant checks.
- [ ] Before deferred stage 10, perform the separately specified ten-agent backend
  scan, recheck changes since review, and pin the external TCP/qdisc/topology
  reference profiles. No ns-3 installation, comparison or Linux/IPVS calibration
  has been carried out by the current implementation block.
- [ ] Before later IPVS measurements or adapter work, confirm that review still
  covers the code being measured. No scientific accuracy claim follows from
  passing local tests or unchanged default reports.

### Zamknięcie wykonania Epic 1 (2026-11-09)

E1.5–E1.16 zapisano jako 12 kolejnych commitów: ec59dff → c8d8601.
Każdy etap przeszedł code review, osobny przegląd jakości, poprawki i końcowy review.
Końcowe sprawdzenia: go test ./..., go vet ./..., build Go; 244 testy frontendu,
lint, TypeScript i build Vite. Biblioteka: 37 presetów i 40 poprawnych przykładów.
Przegląd w przeglądarce objął import dwóch stanów, Start/Stop, podgląd planowanej
topologii, granice czasu i ostrzeżenia przy błędnej lub niezastosowanej edycji.
Pomiary siedmiu krótkich przypadków (warmup + 3 powtórzenia) są lokalnie
w perf-results.md; pełne artefakty: simulator/bin/e116-timelines-final-2026-11-09/.
Plan, wyniki pomiarów i narzędzia benchmarkowe zachowują istniejące wykluczenia Git.
Epików 2–4 nie rozpoczęto; autor wykona zbiorczy review Epic 1.

### Jawne wersjonowanie kontraktów i nazwy API (2026-11-09)

Konfiguracja ma pole scenarioVersion=2, snapshoty snapshotVersion=1, a raporty
pojedynczego przebiegu i serii reportVersion=1. Każdy numer opisuje własny dokument.
Stare pole version jest odrzucane; nie utrzymujemy aliasów API ani ścieżek V2.
Nazwy scenariusza: Scenario, Normalized, Compiled, Normalize, Compile,
DecodeDocument i EncodeDocument. Przykłady oraz korpus walidacji są wyłącznie
w examples/scenarios, a opis kontraktu w examples/scenarios/CONTRACT.md.
Podgląd planowany używa wspólnego canvas z widokiem live i slidera wyłącznie
po zadeklarowanych timestampach; szczegóły pokazują konfigurację bez pomiarów.

Commit: f07febb (refactor: clarify contract versions and unify topology preview).
Sprawdzenia: go test ./..., go vet ./..., build Go; 254 testy frontendu,
lint, TypeScript i build Vite. Przeglad poczatkowy, jakosci i koncowy zakonczone.
Sprawdzenie przegladarkowe: import, slider, Start, finalny snapshot i odrzucenie
starego pola version; raport CLI zawiera reportVersion i scenarioVersion.

### Podzial warstwy aplikacyjnej symulatora (2026-11-10)

Po 5 niezaleznych analizach architektury i 3 review przyjeto podzial:
- simulator/main.go: cienkie wejscie do app.Run, logowanie bledu i kod wyjscia.
- internal/app: flagi CLI, wybor trybu, konfiguracja CLI, pliki scenariuszy,
  serie seedow, tracing oraz zapis raportow.
- internal/live: HTTP/WS bootstrap, admission, Start/Stop, sesja i publikacja.
- internal/execution: wspolne wykonywanie swiata, pacing i metadane eksperymentu.
- internal/testsupport: tylko wspoldzielone dane i pomocniki testowe.

Kierunek zaleznosci: main -> app -> live -> execution; app uzywa tez execution.
Typy konfiguracji CLI i kontrolera pozostaja prywatne. Domyslny scenariusz
jest nadal tworzony od nowa przy kazdym odczycie przez przekazany callback.
Konwersja publicConfig i podsumowanie skompilowanego scenariusza pozostaja
oddzielne; zachowujemy kolejnosc Stop, publikacji, trace i cancellation.
Przenosiny nie zmieniaja logiki silnika, modelu sieci, TCP ani kontraktow.
Go run/build z katalogu simulator nadal uzywa celu '.', tak samo Docker.

Wykonano lokalnie bez commita. Wszystkie 77 oryginalnych testow aplikacji
zachowano; osobny test live pokrywa wydzielone sprawdzenie MSS.
Weryfikacja: pelne go test ./..., go vet ./..., go build ./... oraz testy
app/live z -trimpath. W porownaniu binarek sprzed i po przenosinach wyniki
czterech przebiegow CLI (czysty, straty, static timeline, burst timeline)
sa identyczne po pominieciu WallTime i metadanych kompilacji. Domyslny HTTP
scenariusz, Start/finish i zachowany dokument sa takie same poza runId/build.
Sprawdzono zgodnosc fixture jako wartosci Go i kanonicznego JSON oraz ich
niezaleznosc map, slice i pointerow. Code review -> poprawka sciezki helpera
CLI dla -trimpath -> code quality -> usuniecie duplikatow -> final review:
brak otwartych uwag P1-P3. Root simulator zawiera tylko main.go jako plik Go.

### Uporządkowanie przykładów i dokumentacji losowości — 2026-11-16

Audyt wszystkich 46 źródeł rozkładów: 14 poprawnych definicji przechodzi kompilację
i semantic checker; 29 przykładów błędnych parametrów i 3 szkice nieobsługiwanych
wiązań runtime zwracają oczekiwaną diagnostykę. Wszystkie 37 zwykłych presetów
oraz 14 natywnych JSON-ów rozkładów również przechodzą walidację. Nie zmieniano
semantyki walidatora ani celowo błędnych plików testowych.

Biblioteka domyślnie pokazuje 51 poprawnych scenariuszy/definicji; 32 źródła
diagnostyczne są dostępne wyłącznie w osobnej kategorii. Poprawiono komunikat
ładowania, który wcześniej nazywał nawet poprawne definicje niewykonywalnymi.
Menu dokumentacji grupuje rodziny pod Randomness → Continuous/Discrete,
z zachowaniem istniejących URL-i, tytułów, lazy loading i kolejności artykułów.
Bezpośrednie wejście i historia otwierają aktywnych przodków; linki do sekcji
uwzględniają hash, a zwykłe rerendery zachowują ręczne zwinięcie.

Weryfikacja: 730/730 testów frontendu, TypeScript, ESLint, produkcyjny build,
niezależne review poprawności, jakości i finalne oraz przegląd UI. Test w UI
potwierdził filtrację, prawidłowy komunikat i Compile and apply (HTTP 200),
wybór gałęzi, historię i natywne kotwice oraz brak przepełnienia przy 390 px.


### Commity integracji E5 — 2026-11-19

Każda pośrednia wersja przeszła pełne testy Go i frontendu. Końcowe drzewo odpowiada zreviewowanej implementacji; pliki robocze zachowano bez zmian. Wspólne deklaracje i walidacja są przygotowane w E5.15, a kolejne etapy wprowadzają osobne mechanizmy wykonawcze.

- E5.15: 05d3388 — prepare runtime bindings and sample CPU processing cost
- E5.16: f40fc63 — sample client arrival gaps
- E5.17: 4a0c3ca — sample per-client payload sizes
- E5.18: 4bdee1a — model sampled source gaps and active periods
- E5.19: 3074d51 — sample packet travel time
- E5.20: e4a1d27 — select stable endpoint network classes
- E5.21: a124d4a — model external CPU availability
- E5.22: 024f3e8 — sample available link bandwidth by period
- E5.23: f8731dd — model correlated packet loss
- E5.24: 7eb59c8 — model backend outages and shared incidents
- E5.25: 0bf3d0c — hold TCP connections open after payload
- E5.26: 4695c6e — model quiet client disappearance
- E5.27: 7ff1d6d — model physical packet duplication

## Historia pomiarów E9

Poniższe wpisy opisują stan w chwili danej kampanii. Aktualny status, potwierdzone
commity oraz decyzje później cofnięte albo wdrożone określa
[pełny rejestr decyzji](#e9-rejestr-decyzji) na końcu dokumentu. Wynik jednej
kampanii nie jest sumowany z procentami z pozostałych pomiarów.

## GOMAXPROCS: punkt odniesienia do E9 — 2026-11-27

Pomiar packet flow na Windows/amd64, AMD Ryzen 9 9950X3D (16 rdzeni,
32 wątki logiczne), Go 1.23.2; binarka z rewizji `b070bf2`.
Scenariusz: 50 klientów, 5 backendów, Round Robin, TCP Reno, MSS 1024 B,
rwnd 65535 B, stały koszt CPU LB i backendów 5 µs/pakiet, bez strat,
samplerów, SACK, ECN i delayed ACK. Bez UI, WebSocket, rejestratora,
PostgreSQL i profilera CPU podczas pomiaru.

Jedna gorutyna wykonuje model. Jej wątek jest przypięty do pierwszego
dozwolonego procesora logicznego; wątki pomocnicze runtime/GC zachowują
pełną dozwoloną koligację procesu. `GOGC=100`, `GOMEMLIMIT=off`.
Każda wartość ma dwa świeże procesy: 10 s rozgrzewki i 10 s pomiaru.
Pierwsza seria rosnąco 1→32, druga malejąco 32→1. Czas pochodzi z QPC.
Pakiety/s oznaczają rozpoczęte transmisje egress LB w obu kierunkach,
w tym ACK, pakiety kontrolne i retransmisje.

| GOMAXPROCS | Próba 1: pakiety/s | Próba 2: pakiety/s | Średnio pakietów/s | Względem 32 | Pauzy GC: ms/s |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 310 526 | 333 341 | 321 933 | +16,14% | 1,19 |
| 2 | 284 978 | 272 839 | 278 909 | +0,62% | 94,86 |
| 4 | 272 683 | 268 506 | 270 594 | −2,38% | 146,16 |
| 8 | 272 607 | 311 672 | 292 139 | +5,39% | 161,14 |
| 16 | 275 876 | 299 734 | 287 805 | +3,83% | 146,15 |
| 32 | 269 306 | 285 072 | 277 189 | punkt odniesienia | 153,25 |

We wszystkich wariantach około 42 logiczne alokacje, 2248 B alokowanych
i 8 zdarzeń na pakiet. `GOMAXPROCS=1` miał najwyższą średnią i wygrał
w obu seriach. Rozrzut jest zauważalny; drobne różnice pozostałych ustawień
nie ustalają wiarygodnego rankingu.

Pauzy GC nie oznaczają całego kosztu GC. Przy `1` estymowany mark assist
wynosił około 58,7 ms CPU/s, przy `32` około 5,2 ms CPU/s; część pracy
przenosi się między gorutyną modelu a workerami GC. Osobny wcześniejszy
flamegraph pokazał ścieżkę `gcDrain → preemptM → lock2 → semasleep`.
Wyniki wspierają hipotezę narzutu koordynacji GC, ale nie dowodzą, że całe
16% wynika z synchronizacji. Profil CPU Go na Windows może obejmować
pewne oczekiwania runtime. Nie sumować nakładających się gałęzi profilu.

Do E9: powtórzyć porównanie po dalszym ograniczeniu alokacji. Ewentualny
pomiar przy PDES należy do Future Work; wynik dotyczy obecnego modelu
sekwencyjnego i tego przypięcia wątku.
Nie jest uniwersalnym zaleceniem dla całej aplikacji ani zmianą jej ustawień.

Pełne [wyniki i metadane](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/gomaxprocs-comparison/comparison.json),
[surowe podsumowania prób](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/gomaxprocs-comparison/summary.json),
[skrypt odtworzenia](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/compare-gomaxprocs.ps1)
oraz [flamegraph wcześniejszego pomiaru](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/warm-10s.flamegraph.html)
pozostają lokalnie, poza Git. Binarka i scenariusz mają zachowane hashe SHA-256.

## Dostarczanie pakietów bez callbacków per hop — ustalenie 2026-11-28

Zaakceptowano minimalną migrację `transmitPacket` do rekordu dostarczenia
przechowywanego jako wartość w kolejkach Link/Input/Output. Sześć rodzajów
dostarczenia obsługuje dispatcher w simulation; cele powstają raz na czas życia
endpointu. Zachować instancję pierwotnego klienta i backendu, oznaczenia ECN
osobno dla każdej kopii, ponowne przyjęcie duplikatów przez oryginalną kolejkę,
wszystkie kontrole po oczekiwaniu na CPU oraz dotychczasową kolejność zdarzeń.
Callbacki silnika/CPU i transport sond/telemetrii pozostają obsługiwane.

Warunek przyjęcia optymalizacji: przed zmianą zamrozić aktualne źródła i binarki,
uruchomić te same scenariusze przed/po, a następnie porównać niezmienniki.
Porównanie obejmuje pakiety i bajty wysłane/odebrane/potwierdzone, straty według
przyczyny, retransmisje, ukończenie transferów, przypisania backendów, stan
kolejek/CPU, ECN, sondy i decyzje kontrolera oraz wirtualne czasy. Wykluczać
jedynie jawnie wskazane metadane rzeczywistego wykonania, nie dane modelu.
Jakakolwiek różnica zachowania wymaga wyjaśnienia i poprawienia przed uznaniem zysku.

Przed nowym baseline ustalić stały EndTime mikrobenchmarku, niezależny od b.N.
Stare 128x/130 ms pomijało zdarzenia RTO i read timeout wykraczające poza koniec;
historyczne profile nie są nowym baseline. Przed/po porównywać ten sam zimny
DATA 1024 B + ACK: ns/op, B/op, allocs/op, alloc_objects i alloc_space, a CPU
profilować oddzielnie. Utrzymać ten sam seed, GOMAXPROCS, GC i przypięcie CPU.

Wymagany także poprzedni pomiar całego packet flow: 50 klientów, 5 backendów,
Reno, stałe CPU 5 µs, bez UI/DB, pierwsze 10 s oraz następne 10 s po rozgrzaniu.
Raportować pakiety/zdarzenia na sekundę, alokacje i GC; odróżnić ten headless
przebieg klient → LB → backend → ACK od pełnego frontend/WS/PostgreSQL E2E.
Nowe i stare flamegraphy oraz surowe pomiary zachować obok siebie lokalnie.
Obowiązuje flow implementacja → code review → poprawki → code quality →
poprawki → final review → poprawki → potwierdzenie zgodności i pomiary.

Wykonano lokalnie: wartości pakietu + stałe cele dostarczenia oraz jeden callback
końca transmisji na Link. 8 raportów i 73 punkty kontrolne zgodne przed/po;
testy, vet, code review, quality review i końcowy review przeszły. Bez commita.
Zimny DATA + ACK: 85 → 47 alokacji, 4544 → 3608 B. Naprzemienne 5 par:
32,437 → 30,667 µs, ale wcześniejsza seria 3 prób dała 30,183 → 31,080 µs;
nie uznawać tego za pewne przyspieszenie czasu pojedynczego zimnego flow.
Ten sam rozgrzany przebieg 50/5: 289 016 → 310 228 pakietów/s (+7,34%),
42 → 23 logiczne alokacje/pakiet; 2 procesy na wersję, po 10 s startup + 10 s warm.
Link urósł o 224 B oraz zwiększyły się wpisy FIFO: mniej alokowanego ruchu
nie gwarantuje mniejszego utrzymywanego RAM przy każdej wielkości topologii.
Pełne dane, ograniczenia i nowe flamegraphy:
[raport](../.repo-backups/benchmarks-history-2026-12-03/delivery-2026-11-28/REPORT.md). Przyszłe optymalizacje
również muszą zachowywać te niezmienniki i korzystać z porównywalnego baseline.

### Współdzielony pakiet i copy-on-write — 2026-11-28

Wykonano lokalnie kolejną optymalizację: jeden stabilny snapshot na faktyczne
wysłanie przez TCP, wskaźnik przez łącza, ingress, CPU/chaos LB i CPU backendu.
Odczyt współdzieli pakiet; nowe CE kopiuje nagłówek przed zmianą. Duplikaty mogą
współdzielić niezmienny pakiet, ale mają osobne oznaczenia i ID zdarzeń.
Bufor retransmisji TCP pozostaje oddzielny; każde ponowienie tworzy własny
snapshot po ustawieniu pól wychodzących. Nie wskazywać na slot FIFO, bufor TCP
ani activeTransmission. SACKBlocks pozostaje read-only; zmiana elementów wymaga
kopii tablicy. Czasem życia zarządza GC, bez pooli/refcountów.

Zachowano 8 raportów i 73 punkty kontrolne identyczne przed/po; przeszły testy,
vet i cały flow review. Bez commita. Punkt odniesienia: świeżo zmierzony 5fc342d
z istniejącym komentarzem Link. Zimny DATA+ACK: 3608 → 2360 B (-34,59%),
47 → 49 alokacji; dodatkowe obiekty to snapshot DATA i ACK. Pięć naprzemiennych
par: 34,145 → 29,951 µs (-12,28%), wynik lokalny bez gwarancji statystycznej.
Rozgrzany przebieg 50/5: 318 022 → 374 364 pakietów/s (+17,72%), alokowane
bajty/pakiet 1780 → 1156, liczba alokacji/pakiet 23 → 24. Cykli GC mniej,
ale pauzy GC 142,73 → 145,68 ms/s — nie opisywać wszystkich metryk GC jako lepszych.
Callback dotarcia 224 → 112 B; Link 976 → 856 B. Nie jest to pomiar całego RSS.
Źródła, pomiary, profile i ograniczenia:
[raport COW](../.repo-backups/benchmarks-history-2026-12-03/packet-cow-2026-11-28/REPORT.md).

### Stały walidator backendu — 2026-11-29

Wykonano lokalnie minimalny wariant: istniejący cel dostarczenia przypisany raz
jako walidator serwera, pakiet i oryginalny owner przekazywane do HandleOwnedPacket.
Callback CPU zostaje i sprawdza dostępność oraz właściciela po obsłudze CPU.
Powiązanie walidatora jest stałe przed Start/ruchem; stan backendu i klientów
jest nadal odczytywany w momencie sprawdzania. Bez zmian harmonogramu hosta,
sond i TCP. Etap zapisano później w `2dfcdcf`.
Direct HandlePacket/HandlePacketIf zachowują semantykę.

Testy, vet i cały flow review przeszły; 8 raportów/73 punkty kontrolne identyczne.
49 → 48 alokacji i 2360 → 2344 B na zimny DATA+ACK. Dwa callbacki po 32 B
zastąpione jednym CPU 48 B. DeliverPacket ma 0 flat w profilu bez ECN.
Server strukturalnie rośnie 1184 → 1200 B; Packet i Link bez zmian.

Świeży przebieg 50/5: 362 231 → 362 542 pakietów/s (+0,09%): brak wykazanego
przyspieszenia. Pierwsza seria cold 22,254 → 27,083 µs była wolniejsza po zmianie;
5 naprzemiennych par daje 26,306 → 25,924 µs, ale nowa wersja przegrywa 3 pary
i wygrywa 2. Nie traktować tego jako dowodu poprawy CPU. Pauzy GC wzrosły
136,71 → 149,77 ms/s. Zysk dotyczy jednej alokacji i 16 B, pozostałe wyniki
pozostają jawne do dalszej oceny. Zachowano oryginalne lokalne zmiany balancer.go.
[Pomiary i flamegraphy](../.repo-backups/benchmarks-history-2026-12-03/backend-validator-2026-11-29/REPORT.md).

## Historia optymalizacji obsługi ACK — 2026-11-30

Po review pięciu niezależnych agentów do bieżącej zmiany wybrano tylko dwa
punkty o małym zasięgu: odczyt zakresów SACK wyłącznie po negocjacji oraz
usunięcie zerowania nieaktywnych, liczbowych rekordów `pendingSegment`.
Walidacja opcji SACK nadal obowiązuje dla każdego otrzymanego pakietu;
indeksy, kompaktowanie i częściowe potwierdzenia bufora zachowują swoje zasady.

Pomijanie nieużywanych obserwacji polityki wdrożono 2026-12-01 w lokalnym bloku
pięciu optymalizacji poniżej. Dotyczy dokładnej instancji znanej polityki z pustym
`OnSenderState` i źródeł deklarujących odczyty bez skutków ubocznych. Obserwacje
CUBIC, własnych polityk i wrapperów pozostają aktywne.

**Diagnostykę i współdzielenie `policy.State()` wdrożono 2026-12-01.**
Zakończone zagnieżdżone `queueSegment` może przejąć końcowe odświeżenie
`HandlePacket` albo `sendQueuedData`; lokalna flaga jest unieważniana przed
dalszą obsługą FIN/SACK. Krótki odczyt stanu polityki służy wyliczeniu kredytu
i terminu wysłania, bez przenoszenia przez zmiany stanu lub callbacki.
Oba skróty wymagają dokładnej instancji znanej polityki bez efektów ubocznych
i bezpiecznych odczytów źródła. Własne polityki, wrappery i źródła zachowują
dotychczasowe wywołania; restart po bezczynności wymusza świeży odczyt okna.

**Wdrożono 2026-12-02: tańsze przestawianie RTO w silniku.**
`armDataTimer` używa `RescheduleAfter`: odnawia uchwyt i kolejność planowania,
zmienia termin w istniejącym slocie i naprawia heap. Brakujący timer nadal
powstaje przez `ScheduleAfter`; termin poza `EndTime` anuluje go normalnie.
Pomyślne przestawienie zachowuje właściciela, rodzaj i kontekst zdarzenia,
więc nie wysyła `DiscardEvent`; wywołujący zapisuje zwrócony nowy uchwyt.
Reguła `PreserveRetransmitTimer` w NewReno pozostaje bez zmian.

Punkt odniesienia: rozgrzany profil `dispatch-123-2026-11-30`, 9,40 s próbek CPU,
50 klientów / 5 backendów, Reno, bez SACK i ECN. `handleDataAck`: 30 ms własnego
czasu / 720 ms z wywołaniami; reset RTO 330 ms, `queueSegment` 240 ms,
bezpośrednie `observeSender` 20 ms i obsługa bufora 20 ms. To koszty obecnych
ścieżek, nie prognozowane oszczędności. Każda dalsza zmiana wymaga osobnego
review, sprawdzenia niezmienników i porównania wydajności przed/po.

## Przebudowa zdarzeń po optymalizacjach lokalnych — wdrożona 2026-12-02

Ustalona kolejność: najpierw dalej szukać lokalnych usprawnień na podstawie
`pprof`, analizując czas własny oraz wywołania funkcji. Wyczerpać uzasadnione
możliwości przed większą przebudową. Mały zasięg zmiany nie oznacza pewnego
zysku: każdą optymalizację oceniać przez zgodność wyników modelu i porównawcze
benchmarki. Domyślnie prezentować wyłącznie flamegraph CPU.

Poniższy blok wdrożono 2026-12-02 po akceptacji wspólnego zakresu:

1. **Uchwyt slot + generacja zamiast `Engine.byID`.** Dolne 32 bity identyfikują
   slot + 1, górne generację. Odczyt sprawdza zakres, cały uchwyt i aktywność.
   Wyczerpana generacja wyłącza slot zamiast zawijać numer. `Clear` unieważnia
   wszystkie stare uchwyty przed pierwszym powiadomieniem i zwalnia referencje;
   wyzerowana arena zachowuje historię generacji do zwolnienia silnika.
2. **Osobny numer kolejności planowania.** Remisy rozstrzyga `order uint64`,
   niezależnie od uchwytu, z dotychczasowymi priorytetami zdarzeń.
3. **Przestawianie RTO w istniejącym slocie.** Szczegóły opisano wyżej;
   pozostałe timery zachowują dotychczasowe planowanie.
4. **Sloty zamiast `Link.arrivalEvents`.** Łącze przechowuje pakiet i dokładny
   `EventID` w slocie; silnik przenosi jedynie liczbowy `EventContext`.
   Sprawdzenie uchwytu chroni przed starym dostarczeniem po ponownym użyciu.
   Slot zwalnia referencje przed przekazaniem pakietu dalej; anulowanie,
   wycofanie łącza i granica czasu zachowują dotychczasowe liczniki fizyczne.
   Mapa opóźnionych duplikatów `random.copyEvents` pozostaje bez zmian.

Rekord zdarzenia rośnie z 48 do 64 B; usunięcie map oceniamy na podstawie
pomiarów, nie samego rozmiaru rekordu. Review, porównania niezmienników,
benchmarki i profile CPU: [kampania event-slots](../.repo-backups/benchmarks-history-2026-12-03/event-slots-2026-12-02/RUNBOOK.md).

## E9: wykonane punkty o scope 1 — 2026-12-01

Uproszczono wyrównywanie opcji w `Packet.WireSize` oraz sprawdzanie indeksu
dziecka w heapie. Pełne testy, vet i trzy etapy review przeszły; 16 raportów
CLI i 73 stany pośrednie są identyczne przed/po. Pięć par pomiarów dało
średnio +1,279% PPS na rozgrzanej symulacji, ale dwie pary były wolniejsze;
zimny DATA+ACK trwał średnio o 0,448% dłużej. Nie wykazano jednoznacznego,
powtarzalnego przyspieszenia całego przebiegu. Alokacje pozostają 96 B / 2
na DATA+ACK. Zmiany kodu zapisano później wraz z naprawą korzenia w `f1f9c4d`.

Powtórzono też porównanie `GOMAXPROCS` po ograniczeniu alokacji: wartości
1, 2, 4, 8, 16, 32, po dwa świeże procesy w kolejności rosnącej i malejącej.
Na obecnym kodzie `1` dało około 856 529 pakietów/s, a `32` około 891 269
(-3,898% dla `1`, słabszy wynik w obu rundach). Najwyższą średnią miało `4`:
około 899 031 pakietów/s, tylko +0,871% względem `32`, z mieszaną kolejnością
wyników w rundach. Nie zmieniono ustawień domyślnych. Wynik historyczny z
2026-11-27 pozostaje obserwacją starszej, mocniej alokującej wersji; ponowić
eksperyment po dalszej przebudowie sekwencyjnej; pomiar przy PDES jest w Future Work.

Scenariusz: headless 50 klientów / 5 backendów, RR/Reno, MSS 1024 B,
modelowany koszt CPU 5 µs, bez strat/SACK/ECN/delayed ACK i bez UI/bazy.
Warunki, wszystkie próby, ograniczenia i osobny profil CPU:
[raport scope 1 i GOMAXPROCS](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/REPORT.md).

## E9: naprawa korzenia metodą Floyda — 2026-12-01

Wdrożono dwufazową naprawę tylko przy usuwaniu korzenia: zejście z dziurą
do liścia i umieszczenie zachowanego elementu podczas powrotu w górę.
Usuwanie ze środka kopca zachowuje dotychczasową ścieżkę. Zachowano dokładny
układ tablicy, odwrotne indeksy i kolejność `Clear`; pełne testy, vet i trzy
etapy review przeszły, podobnie świeże porównanie 16 raportów / 73 stanów.

Minimalne porównanie to jeden świeży profil przed i jeden po, każdy z 10 s
rozgrzewania i 10 s rozgrzanej pracy. Łączny udział `moveEventDown` oraz
`moveRootDown` spadł z 4,71% do 2,80% flat i z 5,53% do 4,56% cum.
To pojedynczy pomiar diagnostyczny, bez potwierdzenia przyspieszenia całej
aplikacji. Bez commita. Warunki i surowe profile:
[raport naprawy korzenia](../.repo-backups/benchmarks-history-2026-12-03/floyd-root-2026-12-01/REPORT.md).

## E9: zwalnianie zweryfikowanego slotu hosta — 2026-12-01

`Host.complete` używa prywatnego `releaseSlot`, zamiast ponownie wywoływać
`Take` po sprawdzeniu tokenu. Pomiędzy walidacją i zwolnieniem nie ma callbacku
ani zmiany magazynu pracy. Slot nadal jest zerowany i wraca na tę samą listę
wolnych indeksów przed obsługą FIFO i wywołaniem właściciela.
Publiczne `Take` zachowuje walidację i zwracanie wartości; współdzieli jedynie
kod czyszczenia slotu. Pełne testy, vet i trzy etapy review przeszły.
Kompilator inline'uje helper. Minimalny pomiar: po jednym procesie przed/po,
każdy z pierwszymi 10 s i kolejnymi 10 s pracy. Na rozgrzanym oknie zwalnianie
slotu ma 20 → 10 ms CPU cum (0,21% → 0,10%), ale to różnica jednej próbki.
Nie wykazano przyspieszenia całego przebiegu; profilowane PPS zmieniło się
o −1,76% w rozgrzanym oknie i +1,15% na starcie. `Host.complete` ma większe
cum (26,82% → 30,78%) głównie przez HandleWork/pump, nie przez nowy helper.
Źródła, warunki i ograniczenia: [raport](../.repo-backups/benchmarks-history-2026-12-03/host-release-2026-12-01/REPORT.md).
Zmiany zapisano wraz z bezpośrednim startem ingress w `71b68f4`.

## E9: bezpośredni start pustego ingress — 2026-12-01

Wolne łącze ingress bez oczekujących pakietów pomija dodanie do FIFO,
wyszukanie głowy i jej usunięcie. Zachowuje zwykłą transmisję i podróż przez
silnik. Aktywny profil czasu podróży używa starej ścieżki, żeby sampler nadal
widział kolejkę i mógł wysłać kolejny pakiet bez zmiany zasad przyjęcia.
Brak przygotowanych powiązań losowości zachowuje też dotychczasowy stan po błędzie.

Pełne testy, vet i trzy etapy review przeszły; 16 raportów CLI i 73 stany
pośrednie są identyczne przed/po. Jeden profil przed/po, po 10 s na start
i 10 s na rozgrzane wykonanie: unia metod ingress ma 550 → 470 ms CPU cum
(5,71% → 4,80%) oraz 190 → 60 ms flat (1,97% → 0,61%). Unia uwzględnia nowy
helper, więc nie mylimy przeniesionej pracy z jej usunięciem.
Profilowane PPS: +6,60% w rozgrzanym oknie, −4,47% na starcie; jedna para
nie wykazuje powtarzalnego przyspieszenia całej aplikacji. Bez commita.
[Warunki, wyniki i profile CPU](../.repo-backups/benchmarks-history-2026-12-03/ingress-direct-2026-12-01/REPORT.md).

## E9: pięć lokalnych zmian scope 1–3 — 2026-12-01

Wdrożono: pominięcie odczytu źródła przy zerowym cwnd, skrót dla istniejącego
zdarzenia wysłania przypadającego dokładnie teraz, wczesny powrót z pustego
`Host.pump`, pominięcie pustej obserwacji wbudowanych polityk oraz bezpośredni
start gotowego egressu bez FIFO i heapa. Pierwszy punkt wybiera wariant z
zerowym cwnd; alternatywnej kolejności z odczytem źródła przed cwnd nie dodano.

Skróty źródła wymagają jawnego `PayloadQueriesReadOnly() bool`: bez callbacków,
losowań i zmian stanu podczas odczytu. Własne źródła bez tej deklaracji zachowują
liczbę i kolejność wywołań. CUBIC oraz własne polityki i wrappery nadal otrzymują
obserwacje. Egress z samplerem czasu podróży lub nieprzygotowaną losowością
zachowuje starą ścieżkę. Diagnostyka i resetowanie timerów nie zostały przebudowane.

Pełne testy, vet i trzy etapy review przeszły; 16 raportów CLI i 73 stany
pośrednie są identyczne. Jedna para pomiarów bez profilera: PPS +2,64% na starcie,
−1,52% po rozgrzaniu, +0,59% łącznie. Nie wykazano powtarzalnego przyspieszenia.
Osobny profil CPU: nadawca 12,10% → 9,26% cum; unia egressu, uwzględniająca
nowy helper, 7,38% → 6,56% cum. Alokacje nadal około 48 B / 1 na nadany pakiet.
Poprzednie zmiany host-release i ingress-direct są w commicie `71b68f4`;
bieżący blok zapisano później jako `f2e5083`, zachowując istniejące formatowanie ingressu.
[Warunki, dane i nowe flamegraphy CPU](../.repo-backups/benchmarks-history-2026-12-03/local-five-2026-12-01/REPORT.md).

## E9: układ pól wszystkich wewnętrznych struktur — 2026-12-01

Poprzedni blok pięciu optymalizacji zatwierdzono jako `f2e5083`. Następnie
przeprowadzono audyt 598 struktur w 350 produkcyjnych plikach Go oraz
literałów pozycyjnych w 384 plikach testów. Zakres obejmuje typy robocze całego
backendu, także eksportowane, a nie tylko katalog `internal`.

Konwencja: większe pola przed mniejszymi, z zachowaniem kolejności remisów.
Na wyraźną decyzję autora mniejszy padding ma pierwszeństwo: wyjątek według
wyrównania zastosowano dla Hub, wsClient, cliRecording i Store. Układu nie
dobieramy po nazwie typu ani rozmiarze wskazywanych danych; mierzymy nagłówki
i wyrównanie rzeczywistych pól dla celu kompilacji.

Uporządkowano 147 struktur, 19 literałów otrzymało klucze bez zmiany kolejności
wyrażeń, a sześć konwersji między modelem i schematem ma jawne mapowania nazw.
249 struktur schematów zachowuje kolejność formatu; 5 pomocniczych typów testów
nie wymaga zmian. Generyczny `workSlot[T]` nie ma uniwersalnego rozmiaru pola T.
Ponowny audyt nie proponuje żadnych dalszych zmian. 33 typy zmniejszają się
bezpośrednio; 54 nazwane typy są mniejsze po uwzględnieniu osadzonych pól.
Nie sumować tych oszczędności jako pamięci całej aplikacji.

Przykłady amd64: Sender 1056 → 968 B, receiveConnection 360 → 320 B,
Link 848 → 816 B, Host 464 → 440 B. Packet pozostaje 48 B. Pełne testy, vet,
Linux/amd64 build, trzy etapy review i zgodność AST 101 plików przeszły.
16 raportów CLI i 73 stany pośrednie są identyczne. Jedna para pomiarów bez
profilera dała rozgrzane 943767 → 990925 pakietów/s (+5,00%), bez potwierdzenia
powtarzalności. Alokacje na pakiet nadal około 48 B / 1.

Zmiany układu zapisano w `db45eac`. Przy nowych polach stosować tę samą konwencję
z pomiarem wyrównania i zachowaniem granic kontraktów.
[Pełny audyt, wyjątki, pomiary i CPU flamegraphy](../.repo-backups/benchmarks-history-2026-12-03/struct-layout-2026-12-01/REPORT.md).

## E9: cztery lokalne usprawnienia scope 3–4 — 2026-12-01

Po commicie `0b99746` wdrożono dokładnie cztery pozycje doprecyzowane przez autora:

1. Odbiorca wykorzystuje połączenie sprawdzone po callbacku payloadu do
   natychmiastowego ACK. Timery, FIN i pozostałe ścieżki zachowują walidację.
2. Zakończone zagnieżdżone `queueSegment` przejmuje końcowe `updateWaits` tam,
   gdzie później nie ma zmian stanu. FIN/SACK unieważniają lokalną flagę.
3. Odczyt stanu polityki służy obliczeniu rozmiaru i terminu wysłania wyłącznie
   w bezpiecznym fragmencie. Restart po bezczynności wymusza świeże okno.
4. Łącza powiadamiają jawnego właściciela kolejki przez `linkReady`.
   Puste wyjście pomija obsługę gotowości tylko przy całkowicie bezczynnym
   dispatcherze; rozliczenia budżetu i wakeupy nadal są obsługiwane.

Skróty nadawcy obejmują dokładną instancję znanej polityki bez efektów ubocznych
i źródła deklarujące bezpieczne odczyty. Własne źródła/polityki i CUBIC zachowują
dotychczasowe wywołania. Nie dodano trwałego cache diagnostyki ani zmian do API
polityk. Nowe helpery okna inline'ują się. Link rośnie z 800 do 808 B przez
interfejs właściciela; znikają jednorazowe callbacki gotowości w produkcji.

Testy, vet i trzy etapy review przeszły; 16 raportów i 73 stany pośrednie są
identyczne. Dwie pary pomiarów w przeciwnej kolejności: rozgrzane PPS
1 012 277 -> 1 063 934 (+5,10%), ale druga próba bazowa była zauważalnie
wolniejsza. Zimny DATA+ACK: 16,923 -> 16,418 µs, nadal 96 B i 2 alokacje.
Krótka seria nie dowodzi powtarzalnego zysku; osobny profil CPU jest mieszany.
Zmiany tego etapu zapisano w `cc7d105`. Przebudowę identyfikatorów
zdarzeń, przestawianie RTO i konteksty arrival wdrożono później 2026-12-02;
ich aktualny status i pomiary opisano na końcu dokumentu.
[Warunki, wyniki i nowe CPU flamegraphy](../.repo-backups/benchmarks-history-2026-12-03/scope34-2026-12-01/REPORT.md).

## E9: WireSize przez wskaźnik — 2026-12-01

Poprzedni blok czterech zmian zapisano jako `cc7d105`. Obliczenie rozmiaru
transmisji na głównej ścieżce używa teraz `model.PacketWireSize(*Packet)`;
metoda wartościowa `Packet.WireSize()` pozostaje zgodna i deleguje obliczenie.
Nie zmieniono rozmiarów nagłówków, paddingu ani zasad SACK.

Disassembly potwierdza usunięcie kopii całego 48-bajtowego pakietu przy
wywołaniu z `network.TransmitPacket`. Rezerwacja stosu spada tylko ze 112
do 104 B, bo kompilator współdzieli miejsce na argumenty. To usunięcie kopii
na stosie, nie alokacji pakietu na stercie. Zwarty odczyt polityki wdrożono
w następnym bloku, a przebudowę uchwytów i slotów zdarzeń 2026-12-02.

Testy, vet i trzy review przeszły. 16 raportów i 73 stany pośrednie identyczne.
Zimny DATA+ACK jest w jednej parze wolniejszy: 22,149 -> 23,812 µs; nadal
96 B i 2 alokacje. Dwie pary rozgrzanej symulacji: średnio 1 033 300 ->
1 078 703 pakietów/s (+4,39%), ale osobne pary dają +8,86% i +0,24%.
Kopia zniknęła, lecz powtarzalny zysk całego przebiegu nie jest potwierdzony.
Zmianę zapisano razem z małym odczytem polityki w commicie `d9115d1`.
[Assembly, warunki, wyniki i CPU flamegraphy](../.repo-backups/benchmarks-history-2026-12-03/wiresize-pointer-2026-12-01/REPORT.md).

## E9: mały odczyt polityki congestion control — 2026-12-01

Wdrożono odłożoną wcześniej pozycję: `SendState` zwraca tylko okno, termin
wysłania i flagę ograniczenia nowych danych. Ma 24 B zamiast pełnego `State`
48 B. Diagnostyka nadal pobiera pełny stan. Zmianę zapisano razem
z wcześniejszym WireSize w commicie `d9115d1`.

Opcjonalny czytnik jest wiązany raz z instancją polityki utworzoną przez
fabrykę. Przed odczytem sprawdzamy, czy to nadal ta instancja. Własne polityki
i wrappery zachowują świeże wywołania pełnego `State`, własne terminy i liczbę
odczytów. CUBIC zachowuje obserwacje nadawcy; nie poszerzono cache odczytów.
Koszt zgodności to dwa interfejsy: Sender rośnie z 968 do 1000 B.

Testy całego backendu, vet i trzy etapy review przeszły. 22 raporty CLI i 73
stany pośrednie są identyczne. Dwie pary pomiarów w przeciwnej kolejności:
902 093 -> 923 549 rozgrzanych pakietów/s (+2,38%), ale osobne pary dają
+12,54% i -6,65%. Zysk nie jest potwierdzony. Zimny DATA+ACK:
22,014 -> 22,308 µs, nadal 96 B / 2 alokacje. To ograniczenie konstrukcji
diagnostyki, nie usunięcie alokacji na stercie. Nowy guard ma własny koszt;
profil CPU nie pokazuje wyraźnej oszczędności tej ścieżki.

[Szczegóły, pomiary i CPU flamegraphy](../.repo-backups/benchmarks-history-2026-12-03/congestion-send-state-2026-12-01/REPORT.md).

## E9: uchwyty zdarzeń, przestawianie RTO i sloty arrival — 2026-12-02

Wdrożono wspólnie trzy zaakceptowane punkty: przestawianie RTO w istniejącym
slocie, usunięcie `Engine.byID` oraz zastąpienie `Link.arrivalEvents` slotami
kontekstów. Są wykonane i nie należą już do listy oczekujących optymalizacji.
Nie dodano równoległości ani zmiany szczegółowości modelu.

Uchwyt zawiera slot i generację; osobne `order` zachowuje kolejność zdarzeń.
Wyczerpana generacja wyłącza slot zamiast zawijać uchwyt. `Clear` najpierw
unieważnia wszystkie stare uchwyty i zwalnia referencje; zachowuje wyzerowaną
arenę do przechowania historii generacji. Pomyślne przestawienie RTO zachowuje
właściciela, rodzaj i kontekst, odnawia uchwyt i kolejność, bez `DiscardEvent`.
Brakujący timer planujemy normalnie; termin poza końcem symulacji anuluje go.
Łącze oddaje slot przed przekazaniem pakietu dalej, a dokładny `EventID` chroni
nową zawartość przed starym dostarczeniem. Mapa opóźnionych duplikatów zostaje.

Rekord zdarzenia rośnie 48→64 B; Packet nadal ma 48 B. Trzy etapy review,
poprawki komentarzy, testy i vet zakończone. Zgodność: 22 raporty CLI i 73
stany pośrednie. Zastany niestabilny test zamykania WebSocketu odtworzono też
przed zmianą (2/100 w obu wersjach); końcowy pełny przebieg testów przeszedł.

Dwie pary pomiarów w kolejności ABBA: 1 062 960→1 562 923 pakietów/s na
rozgrzanej symulacji (+47,03%); osobne pary +47,87% i +46,20%. Zimny DATA+ACK
16,127→14,677 µs, nadal 96 B i 2 alokacje. Początkowa próba przekroczyła
odziedziczony limit 200 mln zdarzeń; zachowano jej logi, podniesiono wyłącznie
wspólny limit benchmarku do 5 mld i powtórzono wszystkie cztery procesy.
Wyniki są opisem tej konfiguracji, bez izolowania zysku każdego punktu osobno.

Zmiany zapisano w commicie `b24a7ee`. Szczegóły, kompromisy pamięci, surowe pomiary,
niezależny audyt i CPU flamegraphy:
[raport event-slots](../.repo-backups/benchmarks-history-2026-12-03/event-slots-2026-12-02/REPORT.md).

## E9: TCPState jako jeden bajt — 2026-12-02

`TCPState` zmieniono ze stringa na `uint8`: zero zachowuje pusty stan, kolejne
wartości `iota` oznaczają rozłączne etapy TCP. Nazwy JSON i logów pozostają
czytelne przez `String` i serializację nazw; frontend oraz przejścia stanów
pozostają bez zmian. Pole przeniesiono obok flag w prywatnych strukturach TCP.

Na amd64: TCPState16→1 B, connectionClose128→112 B, receiveConnection320→304 B,
Sender1000→984 B, publiczny CloseState48→40 B. Pojedyncze alokacje Sender i
receiveConnection nadal wpadają w te same klasy Go (1024 i 320 B), więc nie
utożsamiać zmniejszenia struktur ze spadkiem alokowanych bajtów. To inspekcja
układu pamięci, bez nowego pomiaru przepustowości.

[Układ, zgodność i review](../.repo-backups/benchmarks-history-2026-12-03/tcp-state-byte-2026-12-02/REPORT.md).

## E9: leniwy bufor raportów SACK odbiorcy — 2026-12-02

Tablicę `receiveConnection.sackRecent` zastąpiono wskaźnikiem. Bufor pozostaje
`nil` do pierwszego niepustego raportu SACK, potem ta sama tablica służy kolejnym
raportom, także po naprawieniu dziury. ACK/FIN-ACK nadal otrzymuje niezależną
kopię, więc aktualizacja połączenia nie zmienia pakietu już w drodze.

Pole64→8 B, receiveConnection304→248 B na amd64. Klasa pojedynczej alokacji
zmienia się320→256 B, lecz użycie bufora dodaje osobny obiekt64 B. Testy,
vet i trzy review przeszły; pięć raportów scenariuszy przed/po identycznych.
Nie zmieniono wcześniejszej konwersji TCPState; oba bloki zapisano później
w commicie `ac5096d`, razem z kompaktowymi profilami łączy.

[Układ, zgodność i review](../.repo-backups/benchmarks-history-2026-12-03/sack-recent-pointer-2026-12-02/REPORT.md).


## E9: kompaktowe profile łączy — 2026-12-02

Wdrożono sześć ID profili `uint8` i osobny enum `QueuePolicy` w runtime.
Nazwy pozostają w JSON i raportach; jeden rejestr obejmuje cały timeline i klasy
początkowe. Limit 255 różnych profili używanych przez sieć jest sprawdzany przed
Start. `Config` 216→136 B, `Link` 848→720 B. Trzy review, testy i vet przeszły;
zgodność 22 raportów CLI i wartości w 73 punktach kontrolnych. Pomiar ABBA
całych przebiegów: 1 344 009→1 353 162 pakietów/s (+0,68%, bez potwierdzonego
przyspieszenia); alokacje DATA+ACK nadal 96 B/2. Zapisano w `ac5096d`.

[Raport, metodologia i CPU flamegraphy](../.repo-backups/benchmarks-history-2026-12-03/network-config-byte-2026-12-02/REPORT.md).

## E9: indeks instancji klientów po wskaźniku — 2026-12-02

Dotychczasowe zmiany zapisano w `ac5096d`. Następnie dodano `KeyRef()` nadawcy
i klienta oraz osobny indeks `map[*ClientKey]*Client` dla `HasClient`. Klucz już
żyje na stercie i pozostaje niezmienny. Sprawdzenie instancji `== cl` zachowano;
zastąpienie klienta usuwa stary wpis, Shutdown czyści indeks. Mapy routingu nadal
porównują wartości krotek, więc osobne kopie identycznego klucza pozostają poprawne.
Komentarze opisują stabilny adres i unikanie kopiowania/haszowania całej krotki.
Koszt to dodatkowa mapa rejestrowanych klientów.

Trzy review, testy i vet przeszły. Ścisła zgodność 22 raportów CLI i 73 stanów
pośrednich. CPU `HasClient`: historycznie 6,83%; świeża para 6,55→4,17% kumulatywnie,
50,91→29,23 ns próbkowanego CPU na przekazany pakiet. To nie czas jednego wywołania.
ABBA: rozgrzane 1 438 644→1 447 725 pakietów/s (+0,63%), całe przebiegi −2,49%.
Zimny DATA+ACK 21,226→22,738 µs (+7,12%), nadal 96 B/2 alokacje. Sama funkcja jest
tańsza, ale pomiary nie potwierdzają przyspieszenia całej symulacji. Zachowano też
wyniki ujemne. Po review autora zmianę zapisano w `1c2c38e`, razem z późniejszym
indeksem pozostałych gorących map opisanym w rejestrze decyzji.

[Raport i nowe CPU flamegraphy](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/REPORT.md).

## E9: ponowny pomiar GOMAXPROCS po optymalizacjach — 2026-12-02

Porównano 1/2/4/8/16/32 na tych samych binariach przed i po indeksie HasClient:
24 przebiegi po 20 s oraz 6 osobnych przebiegów profilowanych. Po zmianie
najrówniejszy wynik miał P=2: 1,500–1,501 mln pakietów/s. P=32 miał duży rozrzut
1,292–1,524 mln; P=1 około 1,334 mln średnio, mimo pauz GC tylko 0,226 ms/s.
Nie zakładać, że dawne wyniki GOMAXPROCS zachowują ważność po przebudowie ścieżki.

W osobnych profilach po zmianie: widoczny koszt GC 3,09% CPU przy P=2 i 8,05%
przy P=32. Przy P=32 wzrost udziału GC po indeksie wynikał w dużej części z idle
marking; koszt bez idle na pakiet nie wzrósł. To nie potwierdza, że głównym
problemem jest skanowanie dodatkowych wskaźników. Dwa powtórzenia to pomiar
orientacyjny z zauważalnym rozrzutem, a nie dowód uniwersalnego optimum.

[Dane, metodologia, GC i profile](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/gomaxprocs/REPORT.md).

<a id="e9-rejestr-decyzji"></a>

## E9: pełny rejestr decyzji optymalizacyjnych — stan 2026-12-02

Ten rejestr zbiera decyzje o koszcie wykonania od pierwszego profilowania do
commita `1c2c38e`. Jest punktem odniesienia dla aktualnego statusu optymalizacji.
Starsze wpisy wyżej zachowują wyniki i kontekst swoich pomiarów; określenie
„bez commita” w opisie dawnego eksperymentu nie oznacza, że zmiana nadal czeka
na zapisanie. Poniżej rozdzielamy wdrożenia, pomiary, świadomie zachowane
rozwiązania, cofnięte próby i pomysły do sprawdzenia. Pomysł nie jest wdrożeniem.
Identyfikatory OPT-A/B/C są wpisami historii decyzji, nie nową listą commitów.
Odwołania do numerów wewnątrz danego etapu dotyczą wpisów tego samego etapu.

Nawigacja: [początek profilowania i przebudowa transportu/zdarzeń](#opt-etap-a),
[format danych i lokalne uproszczenia](#opt-etap-b),
[dalsza przebudowa i końcowe indeksy](#opt-etap-c).

### Fundamenty wydajności sprzed właściwej kampanii E9

1. **Jeden właściciel modelu i czas wirtualny.** Kolejność pakietów, timerów,
   zmian konfiguracji i kosztów hosta ustala DES, nie scheduler Go ani
   `time.Sleep`. Jedna gorutyna wykonuje model; runtime, GC, HTTP i writer bazy
   mogą korzystać z innych wątków. To daje odtwarzalność i jednoznaczne granice
   mutacji, a nie obietnicę wykorzystania wszystkich rdzeni. PDES i równoległe
   niezależne symulacje pozostają Future Work. W algorytmach routingu usunięto
   mutexy niepotrzebne przy tym kontrakcie właściciela; blokady między faktycznie
   współbieżnymi komponentami aplikacji nadal są uzasadnione.
2. **Kompaktowa konfiguracja i przygotowanie przed Start.** Grupy klientów,
   profile i poprawki rozwiązujemy podczas walidacji/kompilacji. Nie budujemy
   pełnej konfiguracji każdego pakietu ani nie normalizujemy scenariusza na
   ścieżce ruchu. Samplery i ich powiązania powstają wcześniej, a pakiet wywołuje
   przygotowany `Sample`. Hosty i zjawiska zachowują własne deterministyczne
   strumienie RNG; identyczne parametry nie uprawniają do współdzielenia ich stanu.
3. **Telemetria według potrzeb widoku.** Po zawieszeniu UI przy 50 tys. klientów
   zrezygnowano z wysyłania stanu wszystkich endpointów w każdej ramce. Zwykła
   publikacja niesie agregaty; szczegóły klienta, backendu lub LB są subskrybowane
   na żądanie, z kontrolą runID, rewizji, celu i aktualności żądania. Definicje
   topologii można współdzielić do zmiany rewizji. Implementację utrwala
   `ab4beb2`. Nie jest to zysk w samym benchmarku packet flow, który nie uruchamia WS.
4. **Zegar UI oddzielony od zegara modelu.** Interwał publikacji snapshotów
   oznacza czas rzeczywisty. Szybka symulacja nie musi tworzyć tysięcy ramek na
   sekundę tylko dlatego, że szybko mija jej czas wirtualny. Zapis historii
   wyników i decyzje kontrolera mają własne, jawne harmonogramy; nie przestawiamy
   zegara TCP ani nie doliczamy publikacji do limitu zdarzeń modelu.
5. **Historia wyników poza gorącą ścieżką bazy.** Rejestrator zbiera wybrane
   próbki do ograniczonego bufora, a osobna gorutyna zapisuje partie. Progi to
   256 KiB, 1000 rekordów lub 100 ms rzeczywistych; końcowe dane są opróżniane
   także po końcu modelu. Wybrano 16 MiB pojemności początkowej, kontrolę
   całkowitego budżetu, drop próbek przy pełnym buforze i adaptację interwału
   historii, zamiast blokowania DES na SQL. Retry ma limit i backoff z jitterem.
   Mała kopia batcha nie może utrzymywać referencji do dużego backing array;
   kopia i zapisy w locie również zajmują budżet. To osobny zakres E8, nie część
   prezentowanego przyspieszenia czystego modelu.
6. **Statystyki należą do zasobów.** Łącza i hosty aktualizują własne liczniki,
   a prezentacja je odczytuje/agreguje. Nie zastępujemy ich globalnymi licznikami
   dla pozornego skrócenia kodu. `DuplicatedBytes` nie wynika z samego
   `DuplicatedPackets`, ponieważ rozmiary pakietów są różne. Nie usuwamy danych
   diagnostycznych ani mechanizmów TCP, aby nazywać to optymalizacją tego samego
   modelu. Koszt tych operacji można dalej mierzyć.

### Zasady przyjmowania i mierzenia zmian

1. **Najpierw zachowanie.** Przed zmianą zamrażamy źródła, scenariusze, helpery
   i binarki. Porównujemy pakiety, bajty, potwierdzony payload, straty, retry,
   routing, kolejki, CPU, ECN/SACK, health checks, kontroler i czas wirtualny.
   Z porównań CLI wyłączamy jedynie jawne metadane budowy i czas rzeczywisty;
   stany natywne porównujemy dokładnie. Przy zatwierdzonej zmianie reprezentacji
   IPv4/VIP i konfiguracji profili zastosowano jawne, opisane projekcje formatu;
   nie należy przedstawiać ich jako identyczności surowego JSON. Liczba przypadków rosła z 8 do 22
   raportów CLI przy 73 punktach kontrolnych. Zmiana zakresu do IPv4/VIP była
   osobno zaakceptowanym wyjątkiem kontraktu, opisanym w swoim wpisie.
2. **Bez skracania modelu.** Zachowujemy fizyczne odrzucenia, kolejność i
   priorytety zdarzeń, losowania RNG, tożsamość endpointów, powiadomienia i
   granice reentrancy. Odczytu nie wolno cache'ować przez sampler, callback,
   zmianę stanu TCP ani synchroniczną odpowiedź, jeśli nie ma dowodu bezpieczeństwa.
3. **Stały mikrobenchmark.** Jedna operacja to DATA 1024 B oraz powracający ACK,
   nie jeden pakiet i nie samo utworzenie `Packet`. Setup, handshake, kontrola
   wyniku oraz wyparcie cache danych przez 256 MiB są poza timerem. Horyzont
   wynosi jedną godzinę wirtualną niezależnie od `b.N`; dawne 130 ms pomijało
   część timerów i nie stanowi poprawnej bazy do porównania alokacji. Wyparcie
   danych nie oznacza zimnego cache instrukcji ani pełnego hardware cache flush.
4. **Stały benchmark większej ścieżki.** 50 klientów, 5 backendów, RR/Reno,
   MSS 1024 B, rwnd 65535 B, szybkie łącza, CPU LB/backendów 5 µs na pakiet,
   brak strat, SACK, ECN, delayed ACK i samplerów w profilu bazowym. Jeden świat
   działa 20 s rzeczywistych: pierwsze 10 s i kolejne 10 s raportujemy osobno.
   PPS liczy rozpoczęte transmisje egress LB w obu kierunkach, łącznie z ACK,
   sterowaniem i retransmisjami; nie jest goodputem danych aplikacyjnych.
5. **Jawne środowisko.** Zapisujemy Go/OS/CPU, `GOAMD64`, `GOMAXPROCS`, GOGC,
   GOMEMLIMIT i przypięcie wątku. Typowa seria: Go 1.23.2, Windows/amd64,
   Ryzen 9 9950X3D, v1, GOGC=100, GOMEMLIMIT=off, model przypięty do pierwszego
   dozwolonego procesora logicznego. Czas rzeczywisty pochodzi z QPC.
6. **Pomiar bez profilera, profil osobno.** Przepustowość liczymy z sum liczników
   podzielonych przez sumy faktycznego czasu. Powtarzamy kolejność AB/BA lub ABBA;
   zachowujemy wyniki ujemne i odstające. Profilowane PPS nie zastępuje zwykłego
   benchmarku. Większy udział procentowy funkcji nie oznacza większego kosztu
   na pakiet, gdy zmieniła się liczba pakietów lub całkowity czas próbek.
7. **Różne miary pamięci.** `allocs/op` oznacza logiczne alokacje, a pprof może
   pokazywać bloki łączone przez tiny allocator. `alloc_space` oznacza sumę
   alokowanych bajtów, nie żywą pamięć/RSS. `unsafe.Sizeof`, padding i klasa
   alokatora również są różnymi wielkościami. Nie sumujemy oszczędności pól
   osadzonych ponownie jako niezależnych oszczędności całej aplikacji.
8. **Flat, cum i GC.** Czas własny odróżniamy od czasu z potomkami; nakładających
   się gałęzi ani unii nie dodajemy. Pauza GC nie jest całym czasem CPU GC.
   Odróżniamy mark assist, pracę równoległą i idle marking. CPU/pakiet liczymy
   z licznika pakietów dokładnie tego okna profilu. Od uzgodnienia z 2026-11-30
   domyślnie udostępniamy wyłącznie flamegraphy CPU; alokacje nadal mierzymy
   licznikami i celowanym pprof, gdy wymaga tego pytanie.
9. **Review i status.** Implementacja/testy → niezależny code review → poprawki
   → code-quality review → poprawki → final review → poprawki/sprawdzenia
   zgodności → benchmark i raport. Commit następuje zgodnie z bieżącą zgodą
   autora. Zmiana kilku rzeczy razem ma wynik całego bloku; nie przypisujemy
   go osobno każdej części i nie sumujemy procentów różnych kampanii.

### Rejestr kolejnych zmian i eksperymentów

<a id="opt-etap-a"></a>

### Etap A: profilowanie i pierwsza przebudowa (2026-11-27-30)

#### OPT-A01 - 2026-11-27 — najpierw zmierzyć runtime i alokacje pełnej ścieżki

**Powód i mechanizm:** zamiast przypisywać koszt samemu TCP lub heapowi,
zmierzono jedną ciągłą symulację 50/5 z licznikami co sekundę. Kolektor ma
zero alokacji na odczyt. Osobny przebieg profilera ma dwa okna CPU, obejmujące
wszystkie wątki Go, runtime i GC; czas profilowany nie zastępuje baseline.
Profil warm pokazuje m.in. `mallocgc`, hashing/mapy, `container/heap`, kopiowanie
i wywołania Windows runtime. To wskazało kandydatów do późniejszych zmian.

**Wynik i ograniczenia:** pojedynczy pierwotny przebieg dał startup
293820 pakietów/s i warm 288954 pakietów/s; warm około 12,136 mln logicznych
alokacji/s, 619,45 MiB/s, 139,58 cyklu GC/s i 155,14 ms pauz GC/s.
Osobny profil warm ma 13,62 s próbek CPU podczas około 10 s ściennych.
Gałęzie cumulative nakładają się. `runtime.stdcall*`, oczekiwania runtime
i `semasleep` w profilu nie są zliczeniem wywołań systemowych ani dowodem,
że cały koszt stanowi użyteczna praca CPU.

**Syscalle i status:** spróbowano ETW `PROCESS | THREAD | CSWITCH | SYSTEMCALL`
z QPC dla wszystkich wątków procesu. `StartTraceW` odmówiło utworzenia sesji
`SYSTEM_LOGGER_MODE`, Win32 5 `ERROR_ACCESS_DENIED`; sesja nie wystartowała,
`actual_syscall_counts=null`, nie podstawiono alternatywnych zliczeń.
To wykonana diagnostyka, bez zmiany modelu i bez potwierdzonych liczb syscalli.
Źródłowy baseline: zweryfikowany commit `b070bf2`.
[Podsumowanie runtime](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/summary.json),
[opis osobnego profilowania](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/cpu-profile-windows.json),
[niedostępność ETW](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/syscalls-unavailable.json).

#### OPT-A02 - 2026-11-27 — oddzielić cykle wątku, proces, GC i przybliżenie zimnych cache

**Powód i mechanizm:** aby porównać koszt wybranych mechanizmów bez udawania
pomiaru PMU, użyto `QueryThreadCycleTime` dla przypiętego wątku modelu oraz
`QueryProcessCycleTime` dla całego procesu. Krótkie kontrolowane okna mają
wyłączony GC tylko na czas pomiaru i te same checkpointy modelu. Osobne
ciągłe okna po milion zdarzeń zachowują normalny GC i obejmują runtime.
Przed każdym blokiem 256 zdarzeń wykonywano poza timerem sweep 256 MiB
uprzednio dotkniętej pamięci natywnej; blok potem stopniowo się rozgrzewa.

**Niezmienniki i wynik:** 48 par warm/evicted ma zgodną pracę modelu.
Przykładowo scalar CPU 5 µs dał około 13357 → 17099 cykli wątku/pakiet
w eksperymencie warm/evicted (+28,02%); full CUBIC/SACK/ECN/delayed ACK
12234 → 16688 (+36,41%), przy 2000 klientach 12689 → 18836 (+48,44%).
To nie są wyniki optymalizacji ani uniwersalne koszty TCP. Uproszczone profile
generują inną liczbę pakietów, ACK i zdarzeń; część porównań ma inny stan
modelu, a normal-GC startuje z innego checkpointu niż GC-off. Koszt wrappera
pomiaru procesu był znaczący; kontrolowany eksperyment używa tańszego
licznika wątku. Diagnostyczne profile CPU wykonywano osobno.

**Status:** zmierzono Windows-accounted cycles zależne od sprzętu, bez
przeliczania czasu przez nominalne GHz. Nie uzyskano sprzętowych cache misses,
branch misses, IPC ani innych potwierdzonych PMU. Sweep nie dowodzi pełnego
flush cache danych ani instrukcji. Sam wynik nie upoważnia do przepisywania
TCP czy usuwania modelowanych mechanizmów. Baseline `b070bf2`.
[Metoda i wszystkie warianty](../.repo-backups/benchmarks-history-2026-12-03/cycles-2026-11-27/summary.json),
[środowisko](../.repo-backups/benchmarks-history-2026-12-03/cycles-2026-11-27/environment.json),
[liczniki wykonanej pracy](../.repo-backups/benchmarks-history-2026-12-03/cycles-2026-11-27/feature-deltas.json).

#### OPT-A03 - 2026-11-27 — zmierzyć koszt samplerów, zachować dokładną semantykę rozkładów

**Powód i mechanizm:** rozdzielono koszt przygotowanego `samplers.NewInteger`
z produkcyjnym RNG od wpływu jego podpięcia do czasu obsługi CPU wszystkich
hostów. Mikrobenchmarki wyłączają GC tylko w ograniczonych pętlach; pełna
ścieżka zachowuje normalny GC, losową kolejność przypadków i naprzemienne
AB/BA. 75 par E2E obejmuje 15 dozwolonych profili; 17 przypadków mikro obejmuje
też number-only Bernoulli/Poisson, ułamkowe gamma i decimal-bound uniform.
Stała pętla wartości jest odniesieniem mikro, nie produkcyjną ścieżką bez samplera.

**Wynik:** dla tych parametrów studentT kosztował około 2486,64 ns/losowanie,
gamma shape 4 około 995,70 ns, gamma shape 2,5 około 999,62 ns, beta 475,11 ns,
normal 23,17 ns, integer uniform 3,84 ns, constant 1,81 ns. W porównaniu
sparowanych cykli procesu/pakiet studentT miał +101,95%, gamma shape 4
+40,20%, gamma 2,5 +39,75%, beta +26,00%, integer uniform +4,86%, decimal
uniform +10,21%. W wielu innych przypadkach przybliżony przedział obejmuje
zero; nie ustalono drobnego narzutu. Gamma i ścieżki dyskretne/decimal mają
też alokacje; np. weighted/empirical około 16 B i dwie alokacje/losowanie,
decimal uniform około 70 B i 3,75 alokacji/losowanie w tej próbie.

**Niezmienniki, ograniczenia i status:** zachowano produkcyjne parametry,
obcięcia, zaokrąglenia, jednostki i RNG. Realizowane średnie rozkładów nie
są wszystkie identyczne, więc pełnego efektu nie wolno utożsamiać z samym
kosztem samplera. Bernoulli i Poisson mają jednostkę `number`; nie podpinano
ich sztucznie jako czasu CPU w ns. `studentTQuantileCumulativeCPUPercent`
w podsumowaniu cykli pozostaje `null`, więc nie ma zweryfikowanego procentu
tej jednej funkcji z tego artefaktu. To wykonane profilowanie i lista
kandydatów; nie wykonano w tej kampanii przybliżeń rozkładów, tablic
zastępczych, redukcji dokładności ani przedwczesnego przepisywania samplerów.
Baseline `b070bf2`.
[Pełne wyniki, metody i przedziały](../.repo-backups/benchmarks-history-2026-12-03/distributions-2026-11-27/summary.json).

#### OPT-A04 - 2026-11-27 — sprawdzić GOMAXPROCS, pozostawić wynik lokalnym zaleceniem

**Powód i mechanizm:** profil z `gcDrain → preemptM → lock2 → semasleep`
uzasadniał porównanie narzutu koordynacji GC. Zbadano P=1,2,4,8,16,32,
po dwa świeże procesy, raz rosnąco i raz malejąco, 10 s startup + 10 s warm,
ten sam scenariusz, GC, QPC i przypięcie wyłącznie wątku modelu.

**Wynik i niezmienniki:** około 42 logiczne alokacje, 2248 B i osiem zdarzeń
na pakiet pozostają wspólne. P=1 miał najwyższą średnią 321933 pakietów/s,
P=32 277189, różnica +16,14%; P=1 wygrał obie serie. Pozostałe średnie
270594–292139 mają rozrzut, który nie ustala wiarygodnego rankingu małych
różnic. Pauzy GC dla P=1 były około 1,19 ms/s wobec 153,25 ms/s dla P=32,
lecz estymowany mark assist około 58,7 wobec 5,2 ms CPU/s: praca GC
przenosi się między wątkiem modelu a workerami.

**Status:** nie zmieniono globalnego ustawienia aplikacji, nie ogłoszono
uniwersalnego optimum ani nie przypisano całych 16% synchronizacji. Ustalono
powtórzenie po ograniczeniu alokacji; późniejsze powtórzenia z 2026-12-01/02
trzeba opisywać osobno. PDES i jego strojenie pozostają Future Work.
Baseline `b070bf2`.
[Dane porównania](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/gomaxprocs-comparison/comparison.json),
[skrypt](../.repo-backups/benchmarks-history-2026-12-03/runtime-2026-11-27/compare-gomaxprocs.ps1).

#### OPT-A05 - 2026-11-28 — naprawić horyzont zimnego DATA+ACK i rozdzielić rodzaje alokacji

**Powód i mechanizm:** wcześniejszy wariant 128 operacji/130 ms miał koniec
zależny od iteracji i pomijał późniejsze RTO/read timeout. Przed zmianami
produkcyjnymi ustalono identyczny, stały `EndTime=1h` dla obu wersji.
Jedna operacja to DATA 1024 B + ACK na już zestawionym połączeniu, Reno
ograniczone do jednego MSS, 1 Gbit/s, zero travel/loss, CPU 5 µs. Setup,
handshake, sprawdzenia i natywny sweep 256 MiB są poza timerem; fixed `b.N`
zapobiega niepraktycznej kalibracji kosztownych sweepów.

**Wynik i semantyka:** stary profil miał 83 logiczne alokacje/op, 4449 B/op
i około 80 fizycznych bloków/op w `pprof` (10241 bloków/128 operacji).
Nowy poprawiony baseline delivery to 85 alokacji i 4544 B/op. Nie traktować
tych liczb jako regresji implementacji: zmieniła się granica pracy drivera.
Logiczne alokacje `benchmem`/runtime nie są fizycznymi obiektami `pprof`:
tiny allocator grupuje małe żądania, a wzrosty bufora mogą przejść przez granicę
profilowania. `alloc_space` oznacza skumulowany ruch alokacji, bez pomiaru
retained heap/RSS. Profil pamięci rate=1 i profil CPU są osobne od timingów.

**Status:** poprawiony driver przyjęto jako referencję kolejnych kampanii.
Pierwotny zimny profil CPU ma tylko 84 próbki ścieżki pakietu po odfiltrowaniu
sweep; cache eviction zajmuje 96,93% flat całego profilu. Nadaje się do
grubych hotspotów, bez precyzyjnego kosztu funkcji, GC workerów poza stosem
flow ani hardware cycles/op.
[Historyczny profil 128x](../.repo-backups/benchmarks-history-2026-12-03/packet-flow-cold-2026-11-28/flow-128.summary.json),
[CPU i timing](../.repo-backups/benchmarks-history-2026-12-03/packet-flow-cold-2026-11-28/cpu.summary.json),
[poprawiony baseline](../.repo-backups/benchmarks-history-2026-12-03/delivery-2026-11-28/REPORT.md).

#### OPT-A06 - 2026-11-28 — zastąpić callbacki per hop wartościowym rekordem dostarczenia

**Powód i mechanizm:** zagnieżdżone callbacki `transmitPacket` tworzyły
powtarzalne środowiska closure dla każdego przeskoku. `PacketDelivery`
przenosił w tym pierwszym etapie **wartość** 128-bajtowego pakietu oraz
stałego odbiorcę/właściciela przez Link/Input/Output. Sześć przypadków
`deliveryKind` obsługuje dispatcher simulation; cele tworzone są raz na
życie oryginalnego endpointu. To etap poprzedzający pointer/COW, a nie
wdrożenie stabilnego współdzielonego wskaźnika.

**Niezmienniki:** zachowano tożsamość pierwotnego klienta i backendu mimo
ponownego użycia klucza/ID, kontrole po oczekiwaniu na CPU, ECN osobno dla
każdej kopii, ponowne przyjęcie duplikatu do oryginalnej kolejki, rozmiary,
admission i kolejność zdarzeń. Callbacki silnika, CPU, sond i telemetrii
w tym etapie pozostały. Osiem raportów i 73 checkpointy były identyczne.

**Wynik wspólny z decyzją 7:** cold 85 → 47 logicznych alokacji,
4544 → 3608 B/op. Pięć naprzemiennych par 32,437 → 30,667 µs (-5,46%),
ale pierwsza seria trzech prób 30,183 → 31,080 µs (+2,97%). Warm
289016 → 310228 pakietów/s (+7,34%), 42 → 23 alokacje i 2248 → 1780 B
na pakiet; były tylko dwa procesy/wariant, przed-then-po, bez uniwersalnej
gwarancji przyspieszenia. Nie rozdzielono timingowego wpływu dispatchera
i callbacku Link. `transmitPacket` przestało alokować bezpośrednio.

**Status:** wdrożone i zapisane w zweryfikowanym `5fc342d`; historyczne
„No commit made” w raporcie opisuje moment pomiaru. Wartości pakietu
w tranzycie zastąpiła późniejsza decyzja 8.
[Kampania delivery](../.repo-backups/benchmarks-history-2026-12-03/delivery-2026-11-28/REPORT.md).

#### OPT-A07 - 2026-11-28 — jeden callback końca serializacji na Link

**Powód i mechanizm:** aktywne łącze zachowuje swój stan serializacji i używa
jednego zapamiętanego callbacku końca transmisji zamiast nowej closure przy
każdym starcie. Kolejki niosą jawne dane dostarczenia; callback przybycia po
travel i osobny rekord silnika jeszcze wtedy istniały. To nie usunięcie
wszystkich callbacków ani wszystkich alokacji pakietowej ścieżki.

**Niezmienniki i wynik:** zachowano jeden aktywny transfer, stare momenty
startu/końca, kolejność i accounting. Wyniki liczbowe są wspólnym wynikiem
kampanii decyzji 6, bez osobnego A/B tej jednej zmiany. Koszt statyczny
`Link` wzrósł 752 → 976 B (+224 B) i zwiększyły się inline wpisy FIFO;
dochodzi mała closure metody raz na łącze. Mniej krótkotrwałych alokacji
nie dowodzi mniejszego retained RAM w topologii z wieloma pustymi łączami
lub dużymi kolejkami.

**Status:** wdrożone w `5fc342d`; globalna migracja zdarzeń z decyzji 14
zastąpiła później także produkcyjne planowanie tego callbacku.
[Mechanizm i tradeoff](../.repo-backups/benchmarks-history-2026-12-03/delivery-2026-11-28/REPORT.md).

#### OPT-A08 - Kampania 2026-11-28, commit 2026-11-29 — jeden stabilny snapshot na emisję TCP

**Powód i mechanizm:** wartościowy pakiet był nadal kopiowany do kolejek,
CPU/chaos i closure przybycia. Wprowadzono współdzielenie stabilnego
`*Packet` przez całą ścieżkę sieciową. Snapshot powstaje raz na faktyczną
emisję **po** dekoracji wychodzących ECN/CWR/rwnd. TCP send/retry buffer
pozostaje oddzielną wartością; każda retransmisja ma nowy snapshot.
Końcowy odbiornik TCP dostaje lokalną wartość. Nie wolno wskazywać na slot
FIFO, `activeTransmission`, zmieniany TCP buffer ani element przesuwalnego slice.

**Niezmienniki:** odczyt wspólnego pakietu pozostaje immutable; przycinanie
ACK/send-buffer, retransmisja i reuse/compaction kolejki nie zmieniają już
lecącego pakietu. Czas życia utrzymują zwykłe referencje GC, bez poola
i bez manualnego refcountu. W tym etapie tablice SACK tworzone przez TCP są
read-only; modyfikacja elementów wymaga kopii tablicy. Test obejmował m.in.
2052 jednocześnie lecące pakiety i pełną zgodność 8/73.

**Wynik wspólny z decyzją 9:** cold 3608 → 2360 B (-34,59%), lecz
47 → 49 alokacji: dodatkowe dwa obiekty to DATA i ACK snapshot.
Pięć par 34,145 → 29,951 µs (-12,28%); wcześniejsze outliery zachowano.
Warm 318022 → 374364 pakietów/s (+17,72%), 1780 → 1156 B/pakiet,
ale 23 → 24 alokacje/pakiet. Tylko dwa procesy/wariant, bez dowodu
uniwersalnego przyspieszenia. Callback przybycia zajmuje 224 → 112 B,
`Link` 976 → 856 B; sam `Packet` nadal 128 B. To nie pomiar RSS.

**Status:** wdrożone w `f2e6a89`; „implemented locally, without a commit”
w pierwotnym raporcie jest dziś historycznym statusem. Późniejsze zmiany
layoutu i przechowywania kluczy/SACK to odrębne etapy.
[Kampania COW](../.repo-backups/benchmarks-history-2026-12-03/packet-cow-2026-11-28/REPORT.md).

#### OPT-A09 - Kampania 2026-11-28 — kopiować nagłówek wyłącznie przy nowym CE

**Powód i mechanizm:** współdzielony snapshot nie może przenosić zmian ECN
między fizycznymi kopiami. Każde admission/dostarczenie zachowuje osobną
informację o zaznaczeniu. Gdy przybycie wymaga nowego CE i nagłówek nie ma
jeszcze CE, tworzona jest kopia nagłówka; bez zmiany lub dla już CE pozostaje
ten sam wskaźnik. Fizyczne duplikaty współdzielą wyłącznie immutable nagłówek,
mają osobne admission/ECN, zdarzenia i ponowne przejście oryginalnej kolejki.

**Niezmienniki i wynik:** opóźniona kopia nie dziedziczy późniejszego CE
innej kopii; owner/klient/backend i kontrole mapowania pozostają oryginalne.
Regresje sprawdzają pointer sharing, oddzielne CE i COW tylko dla nowego CE.
Liczby alokacji i PPS decyzji 8 mierzą cały wspólny etap, w scenariuszu bez
ECN, więc nie są izolowanym pomiarem ceny CE-COW. Cykli GC było mniej,
ale warm pauzy wzrosły 142,73 → 145,68 ms/s (+2,07%); nie należy twierdzić,
że poprawiono wszystkie metryki GC.

**Status:** wdrożone razem z decyzją 8 w `f2e6a89`; brak poolingu i zmiany
semantyki ECN. [Mechanizm, testy i pomiary](../.repo-backups/benchmarks-history-2026-12-03/packet-cow-2026-11-28/REPORT.md).

#### OPT-A10 - 2026-11-29 — stały walidator backendu zamiast guard closure na każdy DATA

**Powód i mechanizm:** istniejący delivery target przypisano raz jako
server-lifetime validator przed Start/pracą CPU. `HandleOwnedPacket` zachowuje
w CPU closure serwer, pakiet i pierwotnego ownera; po obsłudze ponownie
sprawdza fizyczną dostępność i ownership. Walidator ma stałe powiązanie,
ale odczytuje aktualny stan świata. Guard closure w `DeliverPacket` znika.
`PacketOwner` przeniesiono do `model` z aliasem w network, aby serwer nie
zależał od network/LB.

**Niezmienniki:** nil owner nie omija walidacji; replacement klienta/backendu
podczas oczekiwania nadal blokuje stare dostarczenie. Zachowano oddzielne
semantyki direct `HandlePacket`/`HandlePacketIf`, sondy, telemetry, CPU0,
admission i TCP; 8/73 zgodne.

**Wynik:** dwa środowiska po 32 B zastąpiło jedno 48 B: cold
49 → 48 alokacji i 2360 → 2344 B/op; `DeliverPacket` nie ma już flat
alokacji w profilu bez ECN. `Server` 1184 → 1200 B, Packet/Link bez zmian.
Warm 362231 → 362542 pakietów/s (+0,09%): brak wykazanego zysku.
Pierwsze cold 22,254 → 27,083 µs (+21,70%); pięć par
26,306 → 25,924 µs (-1,45%), lecz after przegrywa trzy pary i wygrywa dwie.
Pauzy GC rosną 136,71 → 149,77 ms/s (+9,55%). Potwierdzono alokację,
bez rozstrzygniętego przyspieszenia CPU lub wyjaśnienia pierwszej regresji.

**Status:** etap zapisany w `2dfcdcf`; pozostawienie CPU closure było celowo
minimalnym zakresem, zastąpionym później typed CPU work z decyzji 18–20.
[Kampania walidatora](../.repo-backups/benchmarks-history-2026-12-03/backend-validator-2026-11-29/REPORT.md).

#### OPT-A11 - 2026-11-29 — observe i supportedMappingPacket odczytują istniejący wskaźnik

**Powód i mechanizm:** zmieniono dwie sygnatury helperów i ich call sites,
aby `connectionState.observe` i `supportedMappingPacket` nie przyjmowały
128-bajtowej wartości pakietu. To usunięcie granic by-value; nie nowy cache,
nie zmiana maszyny stanów i nie nowy właściciel pakietu. Backend validator
i wcześniejsze porządki `isPacketJob` są wspólne obu wariantów.

**Niezmienniki i wynik:** tylko trzy zamierzone ścieżki plików różnią się
między zamrożonymi wersjami, pełne 8/73 zgodne. Nadal 48 alokacji i 2344 B
na cold flow; brak escape pakietu w obu wersjach; supportedMappingPacket
inline w obu. Pięć par cold 28,8442 → 27,7776 µs (-3,70%), wszystkie
faworyzują after. Warm pierwsze dwie pary -5,61%, potwierdzające trzy +0,87%,
wszystkie pięć pooled -1,76% (349177,5 → 343043,2 pakietów/s). Zmiana
kierunku nie ustala stabilnego efektu przepustowości; nie ukryto pierwszej
ujemnej serii. Layout Packet/Link/Server nadal 128/856/1200 B.

**Status:** zachowane i zapisane w `2dfcdcf`, bez deklaracji ogólnego zysku
CPU/GC. [Wyniki wszystkich serii](../.repo-backups/benchmarks-history-2026-12-03/observe-pointer-2026-11-29/REPORT.md).

#### OPT-A12 - 2026-11-29 — przekazać klienta i mapping bezpośrednio do forward

**Powód i mechanizm:** zamiast tworzyć `send` i `valid` wrapper closure
dla każdego kierunku, `forward` dostaje pakiet, pierwotnego klienta,
mapping i wybrane wyjście jako jawne argumenty. Natychmiastowy forwarding
wysyła bez nowego wrappera; opóźniona chaos nadal zapisuje potrzebny
oryginalny kontekst i sprawdza jego aktualność po oczekiwaniu.

**Niezmienniki:** pozostaje nil guard wyjścia, dokładnie jedno losowanie
chaos, identyczny moment admission, capture pierwotnego wyjścia i kontrola
klienta/mapowania po chaos delay. Sondy kontrolne mają dotychczasowe zachowanie.
Zrekonstruowany intermediate zmienia wyłącznie `balancer.go`, zachowuje stary
`Sender` i bindings, a raporty 8/73 nadal pasują.

**Wynik i atrybucja:** intermediate już osiąga 48 → 44 alokacje i
2344 → 2200 B na DATA+ACK. To przypisuje cztery alokacje/144 B do usunięcia
forward wrappers. W 256 operacjach znikają 512 flat obiektów w `forward`
i po 256 w obu `process*Packet`, łącznie 36 KiB. Pozostałe cumulative
alokacje downstream nadal istnieją. Osobny średni czas intermediate
27,637 µs bez matched trzywariantowego runtime nie rozdziela efektu CPU.

**Status:** wdrożone w `2dfcdcf`. Wynik PPS wspólnego głównego A/B jest
opisany przy decyzji 13; nie wolno przyznać go samym wrappers ani samym outputs.
[Kampania i intermediate](../.repo-backups/benchmarks-history-2026-12-03/explicit-output-2026-11-29/REPORT.md).

#### OPT-A13 - 2026-11-29 — jawny PacketOutput i wspólny TransmitPacket

**Powód i mechanizm:** `PacketOutput` wiąże kolejkę, odbiorcę i kierunek
raz dla danej instancji endpointu. Zastępuje niejawne sender bindings, waliduje
kompletność/kierunek rejestracji, a branch `OutputToBackend` dołącza pierwotnego
klienta jako owner; wyjście do klienta ma właściciela w swoim stałym target.
Wspólny `network.TransmitPacket` oblicza WireSize i stan ECN oraz przekazuje
ten sam immutable snapshot do `PacketTransmitter`.

**Niezmienniki:** replacement tego samego ID nie przepina starego output,
odbiorca działa po transmisji/travel, kolejka nadal rozstrzyga admission,
bandwidth, drops i retirement. Delayed chaos zachowuje wyjście i identity.
Osiem raportów/73 checkpointy zgodne przed/po i dla intermediate.

**Wynik całego A/B decyzji 12–13:** clean pięć par warm
365210,1 → 384446,1 pakietów/s (+5,27%), wszystkie pary dodatnie;
cold pięć par 24,3378 → 24,4118 µs (+0,30%), bez ustalonego zysku.
Pierwsze pięć par warm -8,68%, wszystkie dziesięć pooled -1,63%.
Pierwsza after próba miała 163905 pakietów/s i czasowo pokrywała się
z przygotowaniem/audytem intermediate; zakłócenie I/O jest hipotezą,
bez potwierdzonej przyczyny. Clean follow-up ogłoszono primary przed
odczytaniem jego wartości; zachowano wszystkie stare dane i podział grup.
Explicit-output nie daje dodatkowego spadku alokacji ponad intermediate.

**Status:** wdrożone w `2dfcdcf`. Główne porównanie obejmuje oba refaktory,
bez izolowanego wniosku o przyspieszeniu samego branch output/TransmitPacket.
[Źródła, atrybucja i wszystkie serie](../.repo-backups/benchmarks-history-2026-12-03/explicit-output-2026-11-29/REPORT.md).

#### OPT-A14 - 2026-11-29 — globalne EventReceiver + lokalny EventKind zamiast schedule(func)

**Powód i mechanizm:** po lokalnych redukcjach captured state dominowało
w planowaniu zdarzeń. Silnik otrzymuje istniejącego właściciela i lokalny
`EventKind uint16`; `HandleEvent(id, kind)`/`DiscardEvent(id, kind)` kierują
do danych ownera. Zmigrowano TCP sender/receiver, workload/client timers,
Link/Ingress/Egress i procesy losowe, host completion/pump, LB cleanup/chaos/
health, server timers, world availability/timeline/controller/report clocks
oraz CLI checkpointy. Callback adapter jest wyłącznie testowy; wspólny
driver pomiarowy go nie używa. CPU work callbacki i synchroniczni obserwatorzy
pozostają jeszcze oddzielnymi API.

**Niezmienniki:** bez zmiany liczby zdarzeń, czasu, priorytetów
configuration → resource → ordinary, kolejności ID, granic EndTime,
MaxEvents i zakazu reentrant Run. Cancel/Clear zwalnia zapisany kontekst,
bez wykonania akcji modelu. Osiem raportów/73 checkpointy i osiem dodatkowych
CLI zgodne. Podczas review naprawiono reentrant FloodSyn: wartości parametrów
zapisano per EventID zamiast nadpisywać stan starszej sekwencji; regresja
potwierdza SYN `[0,0,1 ms]`.

**Wynik wspólny z decyzją 15:** cold 44 → 26 alokacji,
2200 → 1408 B/op; pięć par 21,7124 → 19,3816 µs (-10,73%). Warm
398331,6 → 467594,6 pakietów/s (+17,39%), pięć preplanned par dodatnich.
Warm 21,5 → 12,5 alokacji i 1076 → 680 B/pakiet. GC pauses spadają,
ale estimated mark assist rośnie o 5,20%. To lokalne wyniki pięciu par.

**Status:** wdrożone w `7656fbf`. Nie było jeszcze poolingu rekordów silnika:
event rośnie 40 → 48 B, ale oba rozmiary są klasą alokatora 48 B.
[Kampania EventReceiver](../.repo-backups/benchmarks-history-2026-12-03/event-api-2026-11-29/REPORT.md),
[review i poprawka FloodSyn](../.repo-backups/benchmarks-history-2026-12-03/event-api-2026-11-29/REVIEW.md).

#### OPT-A15 - 2026-11-29 — przechowywać kontekst zdarzenia u ownera i jawnie go discardować

**Powód i mechanizm:** pojedyncze timery zachowują aktualny ID/pola na
obiekcie; współbieżne pending arrivals, duplicates, chaos i sekwencje mają
wartościowy kontekst identyfikowany pełnym EventID. Odbiorca sprawdza dokładny
ID, wyjmuje/usuwa kontekst przed wywołaniem domeny lub reentrant kodu.
`DiscardEvent` usuwa referencje bez observers, nowych zdarzeń, akcji TCP
czy fałszywego wykonania pracy fizycznej. Odrzucone planowanie za EndTime
nie zatrzymuje nowego kontekstu. Samo osiągnięcie EndTime nie jest Stop.

**Niezmienniki i wynik:** przybycie zachowuje pakiet/target/size, procesy
losowe i timery swoje wersje/identities; cleanup usuwa stale entries.
W `Link.finishTransmission` znikło 2304 flat bloków i 184320 B w 256
flow, lecz nadal zostało cumulative sześć rekordów silnika po 48 B/flow.
W całym flow `Engine.scheduleAt` nadal tworzy 18 rekordów/864 B. Wspólny
wynik timingowy jest w decyzji 14, bez osobnego A/B tej jednej organizacji.

**Tradeoff i status:** retained-world check 10000 klientów, 10000 lecących
SYN i 20006 zdarzeń ma identyczną pracę, ale live heap
174198728 → 179561544 B (+5362816, +3,08%): mapy arrival przechowują
80-bajtowy kontekst zamiast pustego markeru. Live objects spadają 11,67%.
Po Stop pending state jest pusty, a po zwolnieniu świata obie wersje wracają
do 544 B/czterech obiektów od baseline w tej jednej próbie; to nie ogólny
dowód braku leaków ani peak RSS. Wdrożone w `7656fbf`; arrival maps
pozostały do odrębnej przebudowy 2026-12-02.
[Pprof i retained check](../.repo-backups/benchmarks-history-2026-12-03/event-api-2026-11-29/REPORT.md),
[szczegóły pamięci](../.repo-backups/benchmarks-history-2026-12-03/event-api-2026-11-29/memory-check/REPORT.md).

#### OPT-A16 - 2026-11-29 — arena wartościowych event slots i freelist zamiast &event/schedule

**Powód i mechanizm:** po EventReceiver sam rekord silnika stanowił 18
alokacji/864 B na cold flow. `eventSlots []event` przechowuje rekordy
wartościowo, a freelist oddaje wolny indeks. Slot zeruje cały rekord przed
ponownym użyciem. Dispatch kopiuje rekord lokalnie i uwalnia slot przed
receiverem, więc reentrant scheduling lub wzrost slice nie unieważnia stanu
wykonywanego zdarzenia. W tym etapie API scheduler/receiver jest takie samo.

**Niezmienniki i wynik wspólny z decyzją 17:** 16 raportów CLI i 73
checkpointy zgodne; porządek, cancellation, Clear i kontekst ownera bez zmian.
Cold 26 → 8 alokacji, 1408 → 544 B/op; dokładnie znikają 18 rekordów/864 B.
`scheduleAt` nie pojawia się jako alokujący stack steady flow, lecz początkowy
wzrost bufora nadal alokuje. Pięć par cold 26,2442 → 25,0706 µs (-4,47%),
wszystkie dodatnie dla after; wcześniejsze trzy runy 20,7703 → 25,6253 µs
(+23,37%) idą w przeciwnym kierunku i pozostają w raporcie. Warm
432002,4 → 511750,2 pakietów/s (+18,46%), pięć par dodatnich;
12,5 → 4 alokacje i 680 → 272 B/pakiet.

**Tradeoff i status:** po piku 100000 zdarzeń pusty engine zachowuje
4036744 → 10660912 B live growth, dodatkowo 6,317 MiB capacity do reuse.
`Clear` zwalnia bufory, lecz nadal pozostawia bucket capacity `byID`;
retained case 10000 SYN rośnie tylko o 210584 B (+0,117%) w tej próbie.
Normalna praca nie zmniejsza automatycznie areny. Wdrożone w `79d626e`;
późniejszy in-place init i handle generation to inne kampanie.
[Raport bufora](../.repo-backups/benchmarks-history-2026-12-03/event-buffer-2026-11-29/REPORT.md),
[retained heap](../.repo-backups/benchmarks-history-2026-12-03/event-buffer-2026-11-29/memory-check/REPORT.md).

#### OPT-A17 - 2026-11-29 — własny typed heap indeksów slotów z heapIndex do Cancel

**Powód i mechanizm:** wspólna arena potrzebuje oddzielić stałą pozycję
rekordu od zmiennej pozycji w heapie. Kolejka przechowuje indeksy slotów,
rekord ma `heapIndex`, `byID` mapuje EventID → slot. Własne operacje
push/remove/sift zastępują `container/heap`; comparison początkowo kopiuje
rekordy i porównuje `(at, priority, id)`. Aktualizuje się heapIndex przy
każdym ruchu, więc cancellation usuwa właściwe zdarzenie.

**Niezmienniki i wynik:** stabilność kolejności równych czasów, znane/stare
ID, zerowanie slotu i reentrant dispatch są zachowane. Główne PPS/alokacje
to wspólny A/B decyzji 16, bez izolowanego efektu samego heap.
Dodatkowy identical-source mikrobenchmark warmed schedule/execute dał
48,65 → 24,68 ns/op dla jednego pending event i 131,43 → 117,63 ns/op
dla 128; w większym oknie pozostaje około 1 B/op, zero alloc/op jest
zaokrągleniem. Nie należy twierdzić, że dowolny scheduler growth jest bez
alokacji. Osobny warm profil ma `eventLess` 1,34 s flat/12,70%, wskazując
kolejny koszt, bez samodzielnego dowodu przyczyny zysku.

**Status:** wdrożone w `79d626e`. Porównywanie rekordów przez wskaźnik,
inne sifting/Floyd i późniejsze usunięcie `byID` są kolejnymi decyzjami,
których nie należy dopisywać wstecz do tej wersji.
[Kampania indexed heap](../.repo-backups/benchmarks-history-2026-12-03/event-buffer-2026-11-29/REPORT.md).

#### OPT-A18 - Przygotowanie 2026-11-29, pomiary nocą 2026-11-30 — typed CPU WorkReceiver/WorkStore

**Powód i mechanizm:** po reuse event slots pozostały per-job CPU closure
i oddzielne `&packetWork`. Host przyjmuje istniejący `WorkReceiver`,
`WorkKind` i `WorkToken`, bez tworzenia odbiorcy na każdy job.
`WorkStore[T]` trzyma typed wartości w slotach z freelist i monotonnie
zmienianą `uint64` generacją; zero token może reprezentować stateless ownera,
ale token store ma niezerową generację. `Take` kopiuje i zeruje stan przed
wykonaniem domeny; `Clear` zwalnia slices, zachowując historię generacji.
Nie ma mapy/boxing `any` per zapis ani wskaźnika do slotu utrzymywanego
przez resize, sampler lub reentrant odbiorcę.

**Niezmienniki:** owner zapisuje dane przed Submit, ponieważ scalar CPU0
może zakończyć inline. False admission nie wywołuje receivera i pozostawia
cleanup submitterowi. Przyjęta, później porzucona praca dostaje dokładnie
jeden release-only `DiscardWork`. FIFO, losowanie kosztu w tym samym
momencie, tożsamości i wszystkie liczniki zachowane. Engine nie zmieniano
w tej kampanii; 16 CLI i 73 checkpointy zgodne.

**Wynik wspólny decyzji 18–20:** cold 8 → 2 alokacje, 544 → 256 B/op;
znikają trzy closure po 48 B i trzy alokacje starego job po 48 B
(sam struct 40 B, allocator class 48). Pozostają dwa 128-bajtowe snapshoty.
Pięć par cold 43,9218 → 43,8036 µs (-0,27%), bez istotnego efektu czasowego;
warm 354274,9 → 366756,6 pakietów/s (+3,52%), cztery pary dodatnie,
jedna -4,65%. Warm 4 → 1 alokacja i 272 → 128 B/pakiet; spadają
alokacje i GC znacznie wyraźniej niż czas. Baseline z poprzedniej sesji
511750 PPS nie jest kontrolowanym porównaniem tej kampanii.

**Status:** wdrożone w zweryfikowanym `202c546` (commit 2026-11-30 wraz
z późniejszymi zmianami pakietu/heap). Pierwotne „uncommitted” opisuje stan
po tej kampanii. [Kampania CPU work](../.repo-backups/benchmarks-history-2026-12-03/cpu-work-2026-11-29/REPORT.md),
[kontrakt ownership](../.repo-backups/benchmarks-history-2026-12-03/cpu-work-2026-11-29/CPU_API.md).

#### OPT-A19 - 2026-11-29/30 — hostowy FIFO tokenów i rejestr EventID → completion token

**Powód i mechanizm:** zamiast aktywnego `map[*packetWork]` i receivera
`*packetWork` na każde zakończenie, Host sam jest EventReceiver.
Zachowuje `WorkStore[cpuWork]`, kolejkę `[]WorkToken`, busy core accounting
i rejestr `completions map[EventID]WorkToken`. Zakończenie weryfikuje pełny
token/ID/active, usuwa registry, kopiuje i uwalnia job, aktualizuje core/stats,
najpierw uruchamia najstarszych FIFO waiters, potem wywołuje ownera.
Po samplerze ponownie sprawdza generację: sampler może Stop/discard/reuse slot.

**Niezmienniki:** zerowy EventID dla terminu poza EndTime nadal oznacza
przyjętą pracę zajmującą rdzeń do cleanup. `Engine.Clear` zwalnia payload
completion bez fałszywego policzenia zakończonego serwisu; osobny cleanup
Host odpowiada za physical busy/core/discard accounting. CPU0 bypass nie
dodaje zero-time event i zachowuje reentrant pumping, FIFO i liczniki task
versus packet. Stop/reject/stale/reused token/inline completion i sampler-time
shutdown mają osobne regresje.

**Wynik i tradeoff:** brak osobnego A/B host registry, wspólne oszczędności
są w decyzji 18. Pools zachowują capacity: w live travel check heap wzrasta
o 15696 B, a w live CPU queued check o 125688 B względem before.
Queued check ma te same 1023 oczekujące joby i 3072 queue drops, travel
check te same 10000 travelling packets. Stop sprawdza zero pending events,
arrivals, travelling, queued CPU i busy cores; reflection widzi zero active/
nonzero wartości objętych pomiarem store.

**Status:** wdrożone w `202c546`. Po zwolnieniu świata residual heap
after 28584/37280 B wobec before 5120 B; metadata/reflection/numeric maps
diagnostyki pozostawały przy życiu i nie wykonano overhead control.
Nie dowiedziono pełnego baseline recovery ani braku wszystkich leaków.
[Szczegóły Host i retained memory](../.repo-backups/benchmarks-history-2026-12-03/cpu-work-2026-11-29/REPORT.md),
[kontrakt core/completion](../.repo-backups/benchmarks-history-2026-12-03/cpu-work-2026-11-29/CPU_API.md).

#### OPT-A20 - 2026-11-29/30 — typed rejestry domenowe pakietów, probes, raportów i control

**Powód i mechanizm:** migracja objęła wszystkie produkcyjne ścieżki Submit,
nie tylko CPU Host. LB ma osobne typed store packet/probe/report/control;
duży telemetry report nie powiększa hot packet record. Server trzyma
packet/probe/report-request, a controller i report-collection runtime są
stałymi WorkReceiverami. Pośredni LB/server request zachowuje receiver/kind/
token i przekazuje Handle/Discard dalej. Resource-report generation ma
WorkStore liczbowej generacji, a host stats czytane są dopiero przy
zakończeniu, zachowując wcześniejszy moment obserwacji.

**Niezmienniki:** najpierw Take/release kontekstu, potem guard, domena,
observer lub kolejny owner. Client→LB sprawdza mapping po CPU tylko gdy
przechwycony mapping był nie-nil; backend→LB zawsze wymaga identycznego
przechwyconego mapping. Nadal zachowuje się pierwotne wskaźniki client/
server i stały backend validator. Raport/control sprawdza dokładny aktualny
runtime, backend, availability, pending i generację. Discard zwalnia tylko
dane, nie zmienia controller/pending semantics ani nie emituje obserwacji.
Caller-supplied compatibility validity guards mogą pozostać danymi;
Submit nie wytwarza dla nich nowych closure. Test-only hosttest adapter
nie występuje w produkcji ani benchmarku.

**Wynik i status:** efekt alokacji/PPS jest wspólnym wynikiem decyzji 18;
nie mierzono osobno rejestrów control/report ani samego rozdziału stores.
Zachowano wszystkie 16 CLI i 73 checkpointy, w tym controller/report identity
i mapping replacement. Reflection retained check nie obejmował zagnieżdżonego
report-collection store, więc jego cleanup nie jest w ten sposób zmierzony.
Wdrożone w `202c546`. Engine-only synthetic test nie był powtarzany, bo
silnik nie zmienił się w tym etapie; network callbacks i recording sampler
nie należały do tej migracji.
[Wyniki i zakres](../.repo-backups/benchmarks-history-2026-12-03/cpu-work-2026-11-29/REPORT.md),
[API/ownership](../.repo-backups/benchmarks-history-2026-12-03/cpu-work-2026-11-29/CPU_API.md),
[review](../.repo-backups/benchmarks-history-2026-12-03/cpu-work-2026-11-29/REVIEW.md).

#### OPT-A21 - 2026-11-30 — pilot AMD uProf potwierdził tylko próbkowanie czasu, bez PMU

**Powód i mechanizm:** sprawdzono, czy sprzętowe narzędzie uzupełni profile
Go o cycles/instructions/IPC, retired macro-ops, branch mispredictions i
osobno zdefiniowane L1/L2/L3 hit/miss. AMD uProf 6.0.1520.0 zebrał time-based
profile ze stosami użytkownika z zamrożonej binarki
`cpu-work-2026-11-29/after/packet.test.exe`, po uzyskaniu dostępu do drivera
przez elevated execution. Zimny benchmark 256x przeszedł assertions DATA/ACK/
pakietów i zaraportował pod instrumentacją 24050 ns/op, 256 B/op, dwie
alokacje/op. To pojedynczy smoke test, bez A/B i bez nowego baseline.

**Granica pomiaru:** timer Go wyklucza setup, handshake, checks i sweep
256 MiB, ale uProf obejmuje cały proces. Profil trwa 2,027 s, a suma timed
flow to około 6,16 ms; przeważa harness. Nie wolno dzielić całości próbek
lub liczników przez 256 i nazywać wyniku kosztem pakietu. Windows PCM
ostrzega ponadto, że count obejmuje wszystkie zadania wybranego CPU,
nie tylko uruchomiony proces.

**Niepowodzenia i status:** `cpi` z dostępem do drivera zakończyło się
„Core PMC counters are not available”. Info nie wykazuje dostępnych
Core/L3/DF/UMC PMC ani IBS; odnotowuje Microsoft Hyper-V root partition.
Osobny `AMDuProfPcm profile -m ipc` reklamował sześć liczników w info, ale
faktycznie zawiódł przed uruchomieniem workload: `maxGroupCfgCnt(0)` i błąd
konfiguracji PMC. Nie uzyskano cycles, IPC, cache ani branch metrics i nie
użyto force/reset. Nie zmieniano boot, virtualization, security ani aplikacji.
Przyszły pomiar wymaga counter-capable środowiska i zdefiniowanej packet-only
granicy; rozważana alternatywa Linux wymaga równoważnego cold helpera.

**Symbole:** uProf nie odczytał debug Go; raw CSV pozostawiono, a osobny
`go tool addr2line`/`symbolize.mjs` mapuje adresy dokładnej binarki do funkcji
i źródeł. Nie daje to PDB ani odzyskania brakujących inline/stack frames.
To diagnostyka, bez nowej optymalizacji i bez osobnego commita.
[Pełny pilot i ograniczenia](../.repo-backups/benchmarks-history-2026-12-03/uprof-2026-11-30/README.md).

<a id="opt-etap-b"></a>

### Etap B: format danych i lokalne uproszczenia (2026-11-30)

#### OPT-B01 - Kolejność pól ClientKey — 2026-11-30

**Powód i mechanizm.** Przeplatane stringi i porty tworzyły padding w gorącym kluczu map. Najpierw
zgrupowano ówczesne pola stringowe przed portami. Na amd64 `ClientKey` zmalał 64→56 B, a zawierający
go `Packet` 128→120 B. Nie usunięto żadnej części krotki: adresów źródłowego/docelowego, obu portów
ani protokołu. To zmiana układu `ClientKey`, niezależna od późniejszej zmiany reprezentacji
`TCPState`.

**Semantyka.** Pola i ich wartości pozostały takie same; zmieniła się kolejność członków
wewnętrznego JSON. Zachowano wartości i kolejność tablic w 16 raportach CLI i 73 punktach natywnych.
W dodatkowym analizatorze zastąpiono porównanie `JSON.stringify` porównaniem semantycznym,
zachowując oryginalny seal i surowe pomiary; nie powtarzano timingów.

**Wynik i status.** Cold 19 735,8→19 070,4 ns (−3,37%); warm 567 171,4→596 554,7 PPS (+5,18%),
wszystkie pięć par warm dodatnie (+3,42–9,09%), jedna para cold wolniejsza o 1,01%. Standalone
Packet120 nadal zajmował klasę 128 B: 256 B i dwie alokacje/DATA+ACK pozostały identyczne. GC
pogorszyło się: cykle/s 17,62→19,44 (+10,33%), pauzy 17,57→20,92 ms/s (+19,06%), cykle/milion
pakietów +4,89%. Nie przypisywać tej zmianie zmniejszenia alokacji lub GC. **Przyjęte**, później w
zbiorczym `202c546866412c01f7474b3882973bd1dd5df898` (2026-11-30 17:56 +0100). Dowody:
[raport](../.repo-backups/benchmarks-history-2026-12-03/client-key-order-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/client-key-order-2026-11-30/comparison.json), [korekta
analizatora](../.repo-backups/benchmarks-history-2026-12-03/client-key-order-2026-11-30/analysis-amendment.json). Pomiary izolują
kolejność pól w ówczesnym drzewie z innymi pending zmianami, nie cały commit względem rodzica.

#### OPT-B02 - Protocol jako uint8 — 2026-11-30

**Powód i mechanizm.** Zastąpiono 16-bajtowy string jedną wartością `uint8`: 0 unset, 1 TCP, 2 UDP;
enum znalazł się obok portów. Są to rozłączne wewnętrzne ID, nie flagi ani numery protokołów IP.
`Protocol` 16→1 B, `ClientKey` 56→40 B, `Packet` 120→104 B; klasa alokacji pakietu 128→112 B.

**Semantyka.** `String`, natywny JSON i kontrakt frontendowy zachowują `"TCP"`/`"UDP"`, pusty stan i
dotychczasowe zachowanie `null`; JSON odrzuca wartości liczbowe i nieznane nazwy. `TCP|UDP` jest
niepoprawne. UDP pozostaje zarezerwowane. Flow hashing i HMAC SYN cookies nadal kodują pierwotne
nazwy protokołów; utrzymano wektory hash/cookie i routing buckets 53/63. 16 CLI/73 checkpointy
zgodne.

**Wynik i status.** Jedna para smoke allocation, po 256 operacji: 256→224 B/DATA+ACK (−12,5%), po
dwie alokacje. Czasy 20 632→23 384 ns nie są serią przepustowości i nie rozstrzygają przyspieszenia
ani regresji CPU. Brak nowej serii PPS i profili w tej implementacji. **Przyjęte** w `202c546`;
[README protokołu](../.repo-backups/benchmarks-history-2026-12-03/protocol-enum-2026-11-30/README.md),
[before](../.repo-backups/benchmarks-history-2026-12-03/protocol-enum-2026-11-30/before.json),
[after](../.repo-backups/benchmarks-history-2026-12-03/protocol-enum-2026-11-30/after.json),
[provenance](../.repo-backups/benchmarks-history-2026-12-03/protocol-enum-2026-11-30/provenance.json).

#### OPT-B03 - Numeryczne adresy IPv4 i jawny wirtualny adres LB — 2026-11-30

**Powód i mechanizm.** Po wyraźnej akceptacji ograniczenia adresów flow key do IPv4 zastąpiono oba
stringi przez `model.IPv4 uint32`, bez globalnego rejestru adresów i string fallbacku. Pierwszy
oktet zajmuje bity 31–24 niezależnie od endian pamięci. Generatory tworzą wartości liczbowe bez
parsowania tekstu na gorącej ścieżce; parse/string/JSON pozostają na granicach. Logiczne `lb.local`
zastąpiono VIP `198.18.0.1`. `ClientKey` 40→16 B, `Packet` 104→80 B, klasa pakietu 112→80 B.

**Semantyka i jawna zmiana zakresu.** IPv6 i nazwy logiczne przestają być dopuszczalne w adresach
flow key; adresy metadanych backendów są oddzielną konfiguracją tekstową. Zero znaczy 0.0.0.0 i jest
odrzucane, gdy hashing wymaga rzeczywistego adresu. Frontend i JSON nadal pokazują adresy tekstowo.
Hashing i cookies utrzymują length-prefixed tekstowe kodowanie; ich wektory wymagające nowego VIP
przeliczono. Walidacja implementacji obejmuje 16 CLI/73 checkpointy po mapowaniu wyłącznie pełnych
kluczy `DstIP: lb.local→198.18.0.1` (41 270 kluczy); nie jest to zerowa zmiana wszystkich wartości
bez normalizacji. Zaktualizowano też jawne podziały przykładów algorytmów: source hash 6/6, flow
hash 6/6, consistent 5/7, Maglev 8/4.

**Wynik i status.** Implementacyjna para allocation: 224→160 B i nadal dwie alokacje. Późniejsza
właściwa seria izolująca IPv4: cold 19 358,4→19 577,0 ns (+1,13% wolniej; cztery pary lepsze, jedna
+26,54% wolniej), startup +7,78%, warm 649 728,3→701 616,9 PPS (+7,99%; pięć par +5,99–9,94%). Warm
B/pakiet 112,004→80,006 (−28,57%), GC cykle/s −14,74%, pauzy −23,58%. Timing nie dowodzi poprawy
cold. Kampania PPS odwołuje się do wcześniejszej walidacji implementacji przez hashe
źródeł/helperów, nie twierdzi, że ponownie uruchomiła 16/73. **Przyjęte** w `202c546`; [opis
implementacji](../.repo-backups/benchmarks-history-2026-12-03/ipv4-2026-11-30/README.md), [normalizacja
VIP](../.repo-backups/benchmarks-history-2026-12-03/ipv4-2026-11-30/comparison-vip.json), [raport
pomiarów](../.repo-backups/benchmarks-history-2026-12-03/ipv4-perf-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/ipv4-perf-2026-11-30/comparison.json).

#### OPT-B04 - Usunięcie paddingu Packet — 2026-11-30

**Powód i mechanizm.** Uporządkowano istniejące pola `Packet` od większych do mniejszych. Rozmiar
logiczny 80→72 B, padding 11→3 B; nazwy, typy i kod poza deklaracją zostały identyczne. Mniej bajtów
na element w tablicach/slice, ale standalone Packet72 nadal trafia do klasy 80 B. Rozmiar metadanych
nie zmienia modelowanego wire size ani payloadu.

**Semantyka, wynik i status.** Świeże 16 CLI/73 checkpointy zgodne, z dopuszczeniem zmiany
kolejności członków obiektów JSON. Cold 23 146,6→23 216,0 ns (+0,30% wolniej), warm 677 665,7→679
580,0 PPS (+0,28%), tylko 2/5 par warm lepsze (−3,11…+4,77%). Pozostało 160 B i dwie
alokacje/DATA+ACK. Warm GC cykle +1,92%, pauzy +3,88%; nie wykazano materialnego przyspieszenia ani
korzyści GC. Retained heap nie był mierzony. **Przyjęte** jako prostszy mniejszy układ w `202c546`,
bez twierdzenia o CPU speedup. [Raport](../.repo-backups/benchmarks-history-2026-12-03/packet-padding-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/packet-padding-2026-11-30/comparison.json). Korekta renderera Markdown
zachowała oryginalny seal i pomiary:
[amendment](../.repo-backups/benchmarks-history-2026-12-03/packet-padding-2026-11-30/analysis-amendment.json).

#### OPT-B05 - Opcjonalne niemutowalne tablice SACK — 2026-11-30

**Powód i mechanizm.** Zamiast nagłówka slice w każdym `Packet` zastosowano `*[4]SACKBlock` i
aktywny licznik `uint8`; pusty raport pozostaje `nil`. `SACKRanges` udostępnia tylko aktywny prefiks
bez kopii; zgłasza niepoprawny count/brak storage. `Packet` 72→56 B w osobno zamrożonym etapie
`after-sack`.

**Semantyka.** Tablica raportu jest niemutowalna po publikacji; zmiana elementów wymaga kopii. Nadal
obowiązują limity czterech bloków, legalność flag i zakresów, negocjacja SACK, modelowana długość
opcji oraz izolacja snapshotów. Osobna świeża walidacja etapu Packet56: 16 CLI/73 checkpointy. To
inny bufor niż leniwa historia `receiveBuffer.recent` wdrożona 2026-12-02.

**Wynik i status.** Brak oddzielnego timingu tylko dla Packet56; właściwa seria mierzy ten etap
razem ze współdzieleniem klucza z kolejnego wpisu. Każdy niepusty raport wymaga teraz 64-bajtowej
tablicy, wcześniej jeden/dwa/trzy/cztery bloki kosztowały 16/32/48/64 B. Mniejsze zwykłe pakiety są
okupione większym kosztem krótkich niepustych raportów SACK; nie obiecywać uniwersalnego spadku
pamięci każdego ACK. **Przyjęte** w `202c546`. [Raport wspólnego
zakresu](../.repo-backups/benchmarks-history-2026-12-03/packet-storage-2026-11-30/REPORT.md), [walidacja
after-sack](../.repo-backups/benchmarks-history-2026-12-03/packet-storage-2026-11-30/validation/comparison-after-sack.json), [plan
etapów](../.repo-backups/benchmarks-history-2026-12-03/packet-storage-2026-11-30/plan.json).

#### OPT-B06 - Współdzielony stabilny ClientKey zamiast wartości w każdym Packet — 2026-11-30

**Powód i mechanizm.** `Packet.Key` stał się `*ClientKey`; połączenie posiada stabilną niemutowalną
krotkę, którą współdzielą kolejne pakiety. Nie wskazuje ona na pole w przemieszczającym się
rekordzie/FIFO i nie powstaje nowa alokacja klucza przy każdej emisji. `Packet` 56→48 B. Na etapie
tej decyzji mapy, publiczne `Key()` i hash/cookie nadal używają wartości krotki — późniejszy indeks
map po wskaźnikach z 2026-12-02 jest odrębną decyzją.

**Semantyka.** Nil key jest odrzucany na odpowiednich granicach; zmiana tuple wymaga kopii wartości.
Kopiowane `Key()` i stan publiczny nie umożliwiają mutacji klucza połączenia. Zachowano
dotychczasowe kontrole konkretnej instancji endpointu/połączenia po callbackach i przy ponownym
użyciu tego samego tuple; równa krotka nie zastępuje walidacji pierwotnego ownera. Finalny etap ma
własne świeże 16 CLI/73 checkpointy, niezależne od etapu SACK.

**Wynik obu etapów 5–6 i status.** Packet72→48 obniża zimne 160→96 B/DATA+ACK (−40%), nadal dwie
alokacje; jednorazowy klucz powstaje w setup poza packet-only timingiem. Cold 18 686,6→18 447,4 ns
(−1,28%, zakres par −7,53…+6,54%); warm 705 947,7→709 786,5 PPS (+0,54%, trzy pary lepsze i dwie
gorsze −1,30…+2,49%). Wyraźny wynik dotyczy alokowanych bajtów i GC: warm B/pakiet −40%, cykle/s
−34,91%, pauzy −24,49%, nie materialnego speedupu. Oddzielne NewReno/SACK transfery z 0/1/5% loss
dały +2,58/−1,08/+0,14% PPS, więc także bez spójnego zysku timingowego; wszystkie 30 raportów kończy
16 transferów i 268 435 456 potwierdzonych bajtów identycznie. Alokacji/GC tych loss cases nie
mierzono. **Przyjęte** w `202c546`; [raport](../.repo-backups/benchmarks-history-2026-12-03/packet-storage-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/packet-storage-2026-11-30/comparison.json), [oddzielne
straty](../.repo-backups/benchmarks-history-2026-12-03/packet-storage-2026-11-30/loss-runs/comparison.json). Packet48 pozostaje pełną
reprezentacją wartości logicznych i nie jest późniejszym wycofanym eksperymentem Packet32.

#### OPT-B07 - Sąsiadujące wskaźniki w Packet — 2026-11-30

**Powód i mechanizm.** Umieszczono Key i SACKBlocks obok siebie: offsety 0/32→0/8, koniec ostatniego
pointera 40→16. Ogranicza to pointerową część obiektu; nazwy/typy pól, pełna semantyka COW i rozmiar
`Packet` 48 B pozostają. To kolejna zmiana układu, odrębna od usuwania paddingu Packet80→72.

**Wynik i status.** Mierzona wspólnie z kompaktowym buforem z wpisu 8; brak osobnego timingu i brak
pomiaru realnego kosztu skanowania GC dla samej kolejności wskaźników. Cold pozostaje 96 B/two
allocs; nie udawać zmiany klasy alokacji. Świeże 16 CLI/73 checkpointy zgodne dla finalnego
wspólnego zakresu. **Przyjęte** w `202c546`. [Raport i
offsety](../.repo-backups/benchmarks-history-2026-12-03/packet-retention-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/packet-retention-2026-11-30/comparison.json).

#### OPT-B08 - Pointer-free pendingSegment zamiast Packet w buforze retransmisji — 2026-11-30

**Powód i mechanizm.** Sender przechowuje tylko `{Seq uint64, Ack uint64, Size int}` w 24-bajtowych
rekordach bez referencji, zamiast pełnego Packet48. Retransmisja odtwarza pakiet z niezmiennym
kluczem połączenia, pierwotnym ACK, czystymi PSH|ACK i właściwą obsługą ECN. Częściowy ACK nadal
przycina Seq i Size, zachowując oryginalne Ack; nie usuwa się wymaganego stanu retry/SACK.

**Semantyka.** Zachowano porządek pending segmentów, trimming, kompaktowanie, RTO/fast retry oraz
reset po zamknięciu/przerwaniu. Nadal zerowano zużyte rekordy w tej pierwszej implementacji;
rezygnacja z martwych zapisów liczbowych jest późniejszym osobnym wpisem OPT-B17. Nie rozszerzać tej
zgody na rekordy zawierające wskaźniki.

**Wynik wspólny 7–8 i status.** Warm 516 194,9→530 715,5 PPS (+2,81%; trzy pary lepsze, dwie gorsze,
zakres −2,62…+12,33%); cold 38 149,6→39 647,0 ns (+3,93% wolniej; −17,88…+21,49%). Nadal 96 B i dwie
alokacje/DATA+ACK. GC mixed: cykle/s +11,05%, assist +20,24%, pauzy −6,25%. Profil 256 operacji: 513
obiektów po obu stronach, 24 624→24 600 B dzięki jednemu growth bufora 48→24 B; nie zniknęły dwa
snapshoty pakietów. Sender-only diagnostyka 1000 połączeń po handshake, bez payload ACK, ma
identyczne 64 000 pending rekordów, pojemności slice 85 000→64 000 i `capacity*elementSize` 4 080
000→1 536 000 B (−62,35%). Obejmuje to zmianę capacity, nie tylko 50% mniejszy rekord; nie jest
pomiarem total heap/RSS. Oddzielne 0/1/5% loss cases: +3,06/+1,42/+2,17% engine PPS, 30 raportów
identycznych, bez pomiarów allocation/GC i bez ustalania istotności. **Przyjęte** w `202c546`.
[Raport](../.repo-backups/benchmarks-history-2026-12-03/packet-retention-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/packet-retention-2026-11-30/comparison.json),
[probe](../.repo-backups/benchmarks-history-2026-12-03/packet-retention-2026-11-30/retained-senders.go).

#### OPT-B09 - Porównywanie rekordów zdarzeń przez wskaźniki — 2026-11-30

**Powód i mechanizm.** Po usunięciu alokacji `eventLess` stał się dużym kosztem CPU. Zamiast
kopiować dwa 48-bajtowe rekordy, comparator czyta je przez wskaźniki do stabilnych slotów. Assembly
potwierdza usunięcie kopii realizowanych jako trzy 16-bajtowe MOVUPS na rekord; frame
`moveEventDown` 112→16 B. To mniej ruchu na stosie, nie mniej heap allocations.

**Semantyka.** Zachowano time/priority/ID comparator, heap indexes, Cancel i Clear. Wskaźniki
pozostają wewnątrz naprawy bez callbacków ani wzrostu store. Każdy z dwóch etapów kampanii ma własne
świeże 16 CLI/73 checkpointy, a dodatkowo sprawdzono surowe before→after.

**Wynik i status.** Trójwariantowa seria `before/pointers/after`: dla samego pointer comparator cold
20 177→21 338 ns (+5,75% wolniej), startup +13,03%, warm 697 984→809 191 PPS (+15,93%; wszystkie
pięć rund dodatnie +12,16…22,13%). Izolowany silnik przy 128 eventach: 116,84→89,12 ns (−23,73%).
Wciąż 96 B i dwie alokacje/DATA+ACK; warm pauzy GC dla samego kroku +21,04%, assist +24,65%.
**Przyjęte** w `202c546`. [Raport trzech wariantów](../.repo-backups/benchmarks-history-2026-12-03/event-heap-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/event-heap-2026-11-30/comparison.json), [diagnostyka
silnika](../.repo-backups/benchmarks-history-2026-12-03/event-heap-2026-11-30/engine-summary.json).

#### OPT-B10 - Przesiewanie w dół przez przesuwanie dzieci do dziury — 2026-11-30

**Powód i mechanizm.** Po pointer comparator zapisano przesuwany event raz, promując wcześniejsze
dzieci do kolejnych pozycji dziury zamiast wielokrotnie zamieniać obie strony. To zmniejsza
niepotrzebne zapisy przy `eventDown` i utrzymuje odwrotne indeksy. Nie jest to jeszcze późniejsza
metoda Floyda z zejściem do liścia, ani bezpośredni tail transplant z bloku dwunastu zmian.

**Semantyka i wynik.** Ten sam comparator, warunki zatrzymania, fizyczny układ heapu i kolejność
Clear. Dodatkowy krok `pointers→after`: cold 21 338→19 915,8 ns (−6,67%), startup +0,43%, warm 809
191→803 845 PPS (−0,66%, zakres −8,05…+3,07%); nie wykazano dodatkowego speedupu całego symulatora.
Izolowane 128 eventów 89,12→87,24 ns (−2,11%). Całe before→after: cold −1,29%, startup +13,52%, warm
+15,17%; nie przypisywać całego +15,17% samemu temu drugiemu krokowi. Allocations identyczne; dla
całości warm pauzy GC +23,95%, assist +68,99%. **Przyjęte** w `202c546` mimo braku wykazanego
dodatkowego warm zysku. [Raport](../.repo-backups/benchmarks-history-2026-12-03/event-heap-2026-11-30/REPORT.md), [engine
summary](../.repo-backups/benchmarks-history-2026-12-03/event-heap-2026-11-30/engine-summary.json),
[audit](../.repo-backups/benchmarks-history-2026-12-03/event-heap-2026-11-30/AUDIT.md). Encoding-only korekta analizatora UTF-16LE
nie powodowała nowych pomiarów.

#### OPT-B11 - Bezpośrednie wypełnianie zarezerwowanego slotu eventu — 2026-11-30

**Powód i mechanizm.** `allocateEventSlot` rezerwuje indeks, a `scheduleAt` zapisuje pola w
docelowym slocie. Usunięto tymczasowy 48-bajtowy `event` przekazywany przez wartość i kopie
stos→slot; frame `scheduleAt` 160→88 B. Nowy dopisany slot nadal jest zerowany, write barriers
pozostają; to ograniczenie kopiowania bez usunięcia alokacji heap.

**Semantyka.** Reuse slotów, wzrost podczas callbacku, Cancel, Clear i mieszane time/priority/ID
zachowują zasady. Baseline to dokładny finalny snapshot event-heap, nie wcześniejsze PPS; dwa
zmienione pliki production. Świeże 16 CLI/73 checkpointy zgodne.

**Wynik i status.** Cold 23 404,8→23 125,2 ns (−1,19%; cztery pary lepsze), startup +2,91%, warm 768
780→781 950 PPS (+1,71%), ale tylko 2/5 par warm lepsze i 3 gorsze, zakres −4,56…+13,57%. Izolowany
engine praktycznie bez zmian: jedno event 23,95→23,95 ns, 128 eventów 88,54→88,88 ns (+0,38%). Nadal
96 B/two allocs; nie wykazano jednoznacznego throughput gain. **Przyjęte**, commit
`ea31a4fc21c89cccd92a2d3237c6ef672ee09301` z 2026-11-30 18:27 +0100.
[Raport](../.repo-backups/benchmarks-history-2026-12-03/event-inplace-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/event-inplace-2026-11-30/comparison.json), [compiler
findings](../.repo-backups/benchmarks-history-2026-12-03/event-inplace-2026-11-30/compiler-findings.json).

#### OPT-B12 - Eksperyment GOAMD64=v3 — 2026-11-30

**Powód i mechanizm.** Sprawdzono, czy nowszy statyczny target CPU przyspieszy hot path bez zmian
Go. Dokładnie te same 735 źródeł production i cztery helpery skompilowano jako v1 i v3 na
wspierającym sprzęcie; nie zmieniano globalnego ustawienia ani źródeł.

**Semantyka i pomiar.** Oba targety przeszły pełne testy/vet i świeże 16 CLI/73 checkpointy. Cold 22
256,2→23 281,8 ns (+4,608% wolniej), startup −0,472%, warm 832 366,863→838 556,537 PPS (+0,744%).
Warm wygrała wyłącznie pierwsza para (+10,085%), pozostałe cztery przegrały (−0,763…−1,928%); cold
dwie lepsze i trzy gorsze, jedna +19,911%. Engine diagnostic także mixed: jedno zdarzenie −1,176%,
128 zdarzeń +1,531%. Nadal 96 B/two allocs. Brak robust speedupu.

**Decyzja.** **Eksperyment zakończony, v3 nie przyjęto jako default; pozostaje v1**, bez commita
zmieniającego target. AES map hashing i część AVX/AVX2 memmove/memclr/bytealg były już dobierane
dynamicznie również przy v1; to kontekst z lokalnych źródeł Go, nie zmierzona przyczyna wyniku.
Początkowa kontrola metadata błędnie wymagała GOAMD64 w `go version -m` test binary; poprawiono
provenance/rebuilt przed timingiem, nie powtarzano pomiarów dla korzystniejszego wyniku.
[Raport](../.repo-backups/benchmarks-history-2026-12-03/goamd64-v3-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/goamd64-v3-2026-11-30/comparison.json),
[audit](../.repo-backups/benchmarks-history-2026-12-03/goamd64-v3-2026-11-30/AUDIT.md).

#### OPT-B13 - Pominięcie ponownego sprawdzania bindingów skonfigurowanego łącza — 2026-11-30

**Powód i mechanizm.** Złożone porównania profili/process config są potrzebne tylko wtedy, gdy
stochastic bindings nie zostały skonfigurowane. Na ścieżce `random.configured` pomija się ich
ponowne ustalanie dla każdego pakietu. Nieskonfigurowane łącze nadal wykrywa wymagane bindingi i
zgłasza dotychczasowy panic przed ruchem. Stan live, RNG i kolejność samplerów pozostają.

**Wynik i status.** Mierzone razem z punktami 14–15 w kampanii dispatch-123; brak oddzielnej liczby
dla tego skrótu. Łącznie cold 23 428,6→20 820,4 ns (−11,133%; wszystkie pary lepsze, ostatnia
nietypowo −29,022%, pozostałe −5,189…−9,295%), warm 819 774,957→871 229,222 PPS (+6,277%, wszystkie
pięć par +5,716…6,923%), startup +6,146%. 96 B/two allocs bez zmian; 16 CLI/73 checkpointy świeżo
zgodne. **Przyjęte**, commit `b18d50bfc3e9dcc2f2a26d859a60e69d5a68ae13` z 2026-11-30 19:45 +0100.
[Raport](../.repo-backups/benchmarks-history-2026-12-03/dispatch-123-2026-11-30/REPORT.md),
[plan](../.repo-backups/benchmarks-history-2026-12-03/dispatch-123-2026-11-30/plan.json),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/dispatch-123-2026-11-30/comparison.json).

#### OPT-B14 - Odczyty scalar config zamiast kopiowania całego Config w Link.start — 2026-11-30

**Powód i mechanizm.** Usunięto lokalną 216-bajtową kopię `Config`, odczytując potrzebne scalar
ustawienia. Travel i warunek użycia samplera są przechwytywane przed callbackiem, a aktualne
loss/bandwidth odczytywane po nim. Callback nadal może rekonfigurować łącze z dotychczasowym
skutkiem. Nie zamrożono całego configu na wcześniejszej granicy i nie trzyma się pointera przez
sampler.

**Wynik i status.** Assembly: frame `Link.start` 456→240 B, sam typ `Config` bez zmiany. Wspólny
wynik dispatch-123 z 13–15: warm +6,277%, cold −11,133%; bez izolacji efektu tego jednego punktu i
bez zmiany alokacji pakietów. **Przyjęte** w `b18d50b`.
[Raport](../.repo-backups/benchmarks-history-2026-12-03/dispatch-123-2026-11-30/REPORT.md), [compiler
findings](../.repo-backups/benchmarks-history-2026-12-03/dispatch-123-2026-11-30/compiler-findings.json).

#### OPT-B15 - Natychmiastowy powrót z pustego Egress.dispatch — 2026-11-30

**Powód i mechanizm.** Pominięto księgowanie/defer/pętlę dispatchera wyłącznie wtedy, gdy
jednocześnie nie ma ready outputs, budget wait ani wake eventu. Samo puste ready nie wystarcza:
budżet i wakeup nadal wymagają obsługi. Zachowano reentrancy, integral statystyk i planowanie budget
wake.

**Wynik i status.** Wspólny dispatch-123 z 13–14, bez osobnego przypisania speedupu: warm +6,277%,
cold −11,133%. Warm B/pakiet pozostaje około 48, ale MiB/s rośnie 37,53→39,89 przez większy PPS;
cykle GC/s +6,749%, pauzy −11,797%, assist −21,898%. Unchanged-engine negative control nie mierzy
efektu dispatchu. Packet-arrival pointer plumbing i dalsze heap/FIFO punkty pozostawiono wtedy poza
zatwierdzonymi 1–3; część wykonano później w local-batch-12. **Przyjęte** w `b18d50b`;
[raport](../.repo-backups/benchmarks-history-2026-12-03/dispatch-123-2026-11-30/REPORT.md),
[audit](../.repo-backups/benchmarks-history-2026-12-03/dispatch-123-2026-11-30/AUDIT.md).

#### OPT-B16 - Pobieranie zakresów SACK tylko po negocjacji — 2026-11-30

**Powód i mechanizm.** `handleDataAck` wywołuje `SACKRanges` tylko przy `sack.negotiated`. Nadal
każdy otrzymany pakiet przechodzi `ValidSACKOptions` przed obsługą; nie akceptuje się malformed SACK
przez brak negocjacji. Negocjowane puste raporty i scoreboard zachowują dotychczasową ścieżkę.

**Wynik i status.** Mierzone razem z wpisem 17: cold 18 361,4→17 555,6 ns (−4,389%, trzy pary
lepsze, dwie gorsze; duży wpływ pierwszego before), startup −0,021%, warm 841 725→848 440,06 PPS
(+0,798%), ale trzy pary gorsze, dwie lepsze (−1,835…+6,142%). Nie wykazano powtarzalnego throughput
gain. Pozostało 96 B/two allocs; GC zmiany są obserwacjami, nie osobnym dowodem poprawy GC. Świeże
16 CLI/73 checkpointy zgodne. **Przyjęte**, później w `ac7d508c93b6b2ccd6f6166db3c6573322ba6502` z
2026-12-01 00:05 +0100. [Raport low ACK](../.repo-backups/benchmarks-history-2026-12-03/ack-low-bench-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/ack-low-bench-2026-11-30/comparison.json), [odtworzenie baseline z
rzeczywistych backupów](../.repo-backups/benchmarks-history-2026-12-03/ack-low-bench-2026-11-30/baseline-reconstruction.json).

#### OPT-B17 - Rezygnacja z zerowania martwych liczbowych pendingSegment — 2026-11-30

**Powód i mechanizm.** Po uprzednim przejściu na pointer-free `{Seq,Ack,Size}` nie ma referencji do
zwolnienia w skonsumowanym rekordzie. Usunięto zerowanie każdej potwierdzonej pozycji i czyszczenie
nieaktywnego ogona po kompaktowaniu; indeksy i długości nadal odcinają martwe wartości, a reset
zwalnia slice. Częściowe ACK, compact threshold i kolejność pozostają.

**Wynik i status.** Wspólny wynik z 16: warm +0,798% z trzema gorszymi parami, cold −4,389% z
istotnym wpływem jednej obserwacji, bez wykazanego jednoznacznego speedupu i bez redukcji heap
allocations. Ta zgoda nie obejmuje czyszczenia slotów event/host/arrival zawierających referencje.
**Przyjęte** w `ac7d508`; [raport](../.repo-backups/benchmarks-history-2026-12-03/ack-low-bench-2026-11-30/REPORT.md),
[audit](../.repo-backups/benchmarks-history-2026-12-03/ack-low-bench-2026-11-30/AUDIT.md).

#### OPT-B18 - Decyzja o 25 niezależnych przeglądach CPU i lokalnej kolejności prac — 2026-11-30

**Powód i mechanizm.** Zamiast przebudować od razu cały system zdarzeń, przeprowadzono pięć
niezależnych przeglądów każdej z pięciu ścieżek: Client.HandlePacket, TransmitPacket, Host.complete,
Sender.HandleEvent, Engine.removeEvent. Synteza połączyła duplikaty i rozstrzygnęła sprzeczności.
Jednego supplementu po przypadkowej ekspozycji na inny raport nie liczono jako niezależnego;
zastąpił go świeży piąty review. Nie znaleziono uzasadnionych kandydatów HIGH. Potencjał MEDIUM/LOW
i scope 1–5 oznaczały hipotezy do pomiaru, nie uzyskane oszczędności.

**Semantyka i rezultat decyzji.** Review było read-only: 736 hashy źródeł bez zmian, bez nowych
benchmarków/profili. Nie sumowano nakładających się cumulative ścieżek. Wymagano m.in. porzucania
slot pointerów przed samplerem, świeżych lookupów po Route, value ownership kolejek, zachowania RNG
i fizycznego układu heapu widocznego przez Clear. Dwanaście niżej rozpisanych decyzji wykonano
później jako wspólny blok; mniejsze alternatywy i odroczenia pozostają osobno. **Przyjęta metoda i
lokalna kolejność**, nie osobny commit runtime.
[Ranking](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/RANKING.md), [pełna
synteza](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/SYNTHESIS.md), [plan
przeglądów](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/review-plan.json). Istniejący plan dodatkowo
ustalał prezentowanie domyślnie flamegraphu CPU i wyczerpanie uzasadnionych lokalnych zmian przed
większym redesignem.

#### 19–30. Dwanaście osobnych decyzji w local-batch-12 — kampania 2026-11-30, commit 2026-12-01

**Wspólny wynik, bez rozdzielania go na dwanaście przyspieszeń.** Actual working tree zamrożono
przed implementacją, zachowując wcześniejsze pending edity; after różni się 14 ścieżkami production
i testami. Pięć par, oba targety v1: cold 24 185,6→22 653,8 ns (−6,334%, wszystkie pary lepsze),
startup +11,061%, warm 788 421→887 188 PPS (+12,527%, wszystkie pięć par +11,843…14,146%). 96 B i
dwie alokacje/DATA+ACK pozostają; warm B/pakiet praktycznie 48. MiB/s +12,525%, cykle GC/s +12,320%,
pauzy −0,301%, estymowany assist +63,333% przy małej wartości bezwzględnej: brak niezależnej ogólnej
korzyści GC. Świeże 16 CLI/73 checkpointy zgodne, focused/full tests/vet i review przechodziły. Nie
badano każdego punktu osobnym A/B; wszystkie pozycje mają **status przyjęte**, zweryfikowany commit
`ac7d508c93b6b2ccd6f6166db3c6573322ba6502` (2026-12-01 00:05 +0100). Główne źródła:
[raport](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/REPORT.md),
[wyniki](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/comparison.json), [code
review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/code-review.md), [final
review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/final-code-review.md),
[audit](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/AUDIT.md).

#### OPT-B19 - Reno.State: bezpośrednia budowa pełnego wyniku

**Powód/mechanizm:** nie budować najpierw 48-bajtowego `ClassicWindow.State`, potem zmieniać phase i
ponownie kopiować; złożyć końcowy pełny State raz. **Semantyka:** identyczne window, threshold,
`LimitsNewData`, zerowy pacing deadline, ścisły warunek `<` przy slow start i override fastRecovery.
Nie zmieniano jeszcze kontraktu Policy ani nie zastępowano State kompaktowym SendState.
**Wynik/status:** część wspólnego +12,527% warm/−6,334% cold; brak izolacji tego punktu, przyjęte w
`ac7d508`. [Opis zakresu i review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/code-review.md).

#### OPT-B20 - Przekazanie właśnie zwalidowanego kontekstu LB

**Powód/mechanizm:** po sprawdzeniu klienta i mapping w HandleWork przekazać je do prywatnego
process helpera, bez identycznych kolejnych composite-map lookups. **Semantyka:** zachować walidację
pierwotnej instancji po oczekiwaniu na CPU, różne nil guards dla kierunków client/server i świeży
lookup mapping/output po Route i jego selektorach/observerach; nie usunąć draw RNG dla chaosu.
**Wynik/status:** część wyniku całego bloku, bez osobnego speedupu, przyjęte w `ac7d508`; nie jest
późniejszym globalnym przejściem map na klucz pointerowy. [Final
review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/final-code-review.md).

#### OPT-B21 - Bezpośredni transplant ostatniego indeksu w removeEvent

**Powód/mechanizm:** wpisać ostatni żywy slot w usuwaną pozycję zamiast swapować go z umierającym
slotem i zapisywać zbędne inverse-index/tail zero. Ogon kolejki zawiera tylko liczby. **Semantyka:**
zachować down-then-up repair, sentinel −1 usuwanego rekordu, wszystkie żywe odwrotne indeksy oraz
dokładny fizyczny prefiks heapu, bo Clear obserwuje jego kolejność; pełne czyszczenie rekordu eventu
przed callbackiem pozostaje. **Wynik/status:** część wspólnego wyniku, brak izolacji, przyjęte w
`ac7d508`. [Review exact heap layout](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/code-review.md).

#### OPT-B22 - Scalar update slotów Host.start zamiast kopiowania cpuWork

**Powód/mechanizm:** prywatny accessor zwraca generation-checked slot, a start zmienia tylko
active/completion; nie kopiuje i nie nadpisuje całego rekordu pracy. **Semantyka:** active/busy jest
widoczne przed samplerem; wszystkie slot pointers kończą lifetime przed samplerem i są pobierane
ponownie po nim wraz z kontrolą generacji, ponieważ callback może stop/reuse/grow. Oryginalny
completion event nadal jest planowany po samplerze nawet po odrzuceniu starej pracy, zgodnie ze
starym zachowaniem. **Wynik/status:** część wspólnego pomiaru, przyjęte w `ac7d508`; nie mylić z
późniejszym release already-validated host slot.
[Review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/code-review.md).

#### OPT-B23 - Jednorazowy odczyt klucza przesuwanego eventu w heap repair

**Powód/mechanizm:** zapamiętać time/priority/ID przesuwanego rekordu wewnątrz naprawy zamiast
ładować te same pola i sprawdzać indeks przy każdym child comparison. **Semantyka:** ten sam
leksykograficzny comparator, tie breakers, child choice i stop condition; brak pointerów/keys
przenoszonych przez callbacki. **Wynik/status:** tylko wspólny wynik, przyjęte w `ac7d508`. [Synteza
z uzasadnieniem kosztu i ryzykiem spills](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/SYNTHESIS.md),
[final review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/final-code-review.md).

#### OPT-B24 - Synchroniczne argumenty arrival przez pointer do własnego snapshotu

**Powód/mechanizm:** ograniczyć pośrednie kopie 72-bajtowego arrival w private Input/Output/Link
helperach, przekazując pointer do lokalnego owned snapshotu. `setDelivery` otrzymuje świeżo
wyzerowany lokalny rekord. **Semantyka:** retained queues, active transmissions, duplicate i
arrival-event records nadal posiadają wartości; managed FIFO head jest kopiowany przed samplerem.
Nie zatrzymuje się pointera do slotu kolejki przez reentrancy; pakiet/original owner i CE każdej
kopii zachowują lifetime. **Wynik/status:** wspólny wynik bez zmiany 96 B/two allocs, przyjęte w
`ac7d508`; nie globalna rezygnacja z wartości-owned kolejek.
[Review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/code-review.md), [quality
review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/quality-review.md).

#### OPT-B25 - Tańszy discriminator skonfigurowanego loss process

**Powód/mechanizm:** zamiast kopii i porównania całego LossProcessConfig badać wymagane przez
walidację `GoodDuration`/`GoodDurationProfile`. Wybrano odczyt istniejących pól, bez nowej cached
flag do utrzymywania przy reconfiguration. **Semantyka:** pełna walidacja configu pozostaje, brak
obu pól identyfikuje disabled process; aktualny config nadal jest odczytywany po travel samplerze.
Scalar/process transitions, profile timing i RNG zachowują kolejność. **Wynik/status:** wspólny
wynik, przyjęte w `ac7d508`. [Review i komentarz o
niezmienniku](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/quality-review.md).

#### OPT-B26 - Wczesny powrót z walidacji zerowej liczby bloków SACK

**Powód/mechanizm:** po sprawdzeniu legalności SACK-permitted/SYN zakończyć walidację count=0 przed
konstruowaniem `SACKRanges`. **Semantyka:** nie usuwa się initial guard, malformed
count/storage/flags/ranges nadal są odrzucane, nieużywany nie-nil storage przy count=0 nadal jest
dopuszczalny. Negocjowane puste raporty w sender scoreboard nadal są obsługiwane. To osobna decyzja
od pobierania ranges tylko przy negocjacji w 16. **Wynik/status:** wspólny wynik, przyjęte w
`ac7d508`. [Review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/code-review.md),
[synteza](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/SYNTHESIS.md).

#### OPT-B27 - Pominięcie arytmetyki Host.accountTime przy elapsed == 0

**Powód/mechanizm:** liczne complete/pop/start odbywają się w tej samej chwili wirtualnej; nie
wykonywać wtedy mnożeń i zapisów integral. **Semantyka:** nadal wszystkie wywołania i dodatnie
przedziały; guard jest `==0`, nie `<=0`, więc nie zmienia istniejącej obsługi ujemnych/overflow.
Sampler, FIFO, callback-time Stats, queue/core capacities i stop zachowują granice księgowania.
**Wynik/status:** udział zerowych przedziałów nie został osobno zmierzony; tylko wynik bloku,
przyjęte w `ac7d508`. [Synteza](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/SYNTHESIS.md), [final
review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/final-code-review.md).

#### OPT-B28 - Tani wystarczający guard reprezentowalności przed admission division

**Powód/mechanizm:** dla zwykłego rozmiaru `size <= floor(MaxInt64/8e9)` transmisja jest
reprezentowalna nawet przy jednym bit/s; nie wykonywać division wyłącznie po to, aby wyrzucić wynik
walidacyjny. Dla pozostałych wejść zachować oryginalny dokładny fallback. **Semantyka:** negative
size checks, ceiling rounding, overflow, panic order/text i walidacja przed counters/full-queue
rejection pozostają; rzeczywisty serialization start i budget nadal obliczają aktualne duration po
reconfiguration/sampling. Alternatywy z unsigned 128-bit product nie traktować jako wdrożonej.
**Wynik/status:** wspólny wynik, przyjęte w `ac7d508`; nie pominięto obowiązkowego wyliczania czasu
transmisji. [Synteza wariantów](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/SYNTHESIS.md),
[review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/final-code-review.md).

#### OPT-B29 - readyOutputs.Less bez kopii pełnych rekordów

**Powód/mechanizm:** comparator odczytuje head queue-time/sequence przez krótkotrwałe pointers/keys
zamiast kopiować dwie pełne 96-bajtowe struktury. **Semantyka:** identyczny leksykograficzny
porządek i tie breaker, brak zatrzymania pointera przez dispatch/sampler. **Wynik/status:** brak
direct samples komparatora i osobnego A/B; tylko wynik bloku, przyjęte w `ac7d508`.
[Ranking](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/RANKING.md), [raport
implementacji](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/REPORT.md).

#### OPT-B30 - Jawne końcowe powiadomienie finiteStream.Start zamiast defer

**Powód/mechanizm:** usunąć zachowany w assembly narzut defer, wywołując `changed` jawnie po
zakończeniu tych samych aktualizacji pól. **Semantyka:** dokładnie jedno powiadomienie w tym samym
momencie, z tą samą możliwością reentrancy; nie rozszerzono skrótu na sampled variable sources ani
nie usunięto diagnostyki. **Wynik/status:** zysk tylko jako część całego bloku, przyjęte w
`ac7d508`. [Raport](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/REPORT.md), [final
review](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/final-code-review.md).

#### Rozstrzygnięte alternatywy i backlog udokumentowane na tym etapie

Poniższe pozycje zachowują historię wyboru między wariantami. Nie przypisujemy im wyników
benchmarków z innych zakresów. Źródłem pierwotnego wyboru jest
[SYNTHESIS](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/SYNTHESIS.md),
[RANKING](../.repo-backups/benchmarks-history-2026-12-03/pprof-local-review-2026-11-30/RANKING.md) oraz historyczne sekcje
obsługi ACK i przebudowy zdarzeń wyżej.

1. **Mały odczyt window/limit/deadline zamiast pełnego Policy.State.** Na 2026-11-30 odłożony
   szerszy scope 5; lokalne Reno.State z 19 wybrano wcześniej. To alternatywa usuwająca ten sam
   projection, nie drugi sumowalny potencjał. Wymaga zachowania custom wrapperów i override pacing
   oraz CUBIC observation. **Później wdrożone 2026-12-01** jako SendState, commit
   `d9115d1363925a96e1b06cd93eec517691f834c7`; szczegółowy wynik opisuje OPT-C11 i
   [raportu congestion-send-state](../.repo-backups/benchmarks-history-2026-12-03/congestion-send-state-2026-12-01/REPORT.md).
2. **Release już zweryfikowanego slotu hosta bez drugiego Take.** Na 2026-11-30 follow-up LOW z
   szacowanym envelope 40 ms, a nie oszczędnością 40 ms. Zachować pointer clearing, free-list order
   i publiczne Take. **Później wdrożone 2026-12-01**, `71b68f48bcc674ce8b9ce4d1986f0e026885ad4a`,
   [raport](../.repo-backups/benchmarks-history-2026-12-03/host-release-2026-12-01/REPORT.md).
3. **WireSize padding `(optionBytes+3)&^3`.** Na 2026-11-30 LOW scope 1 uzasadniony clampingiem
   opcji do 0..36, bez zmiany wire semantics. **Później wdrożone 2026-12-01**,
   `f1f9c4da82eecb4533da21392afaaa12cb4cfb5f`, [scope1](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/REPORT.md).
   Nie mylić z fizycznym paddingiem struktury Packet z 4.
4. **WireSize przez pointer z zachowaniem value API.** Oddzielny LOW scope 5: inlining nie usunął
   istniejącej 48-bajtowej kopii w callerze. **Później wdrożone 2026-12-01**, `d9115d1`,
   [raport](../.repo-backups/benchmarks-history-2026-12-03/wiresize-pointer-2026-12-01/REPORT.md). Nie sumować z paddingiem jako
   dwóch zmierzonych kosztów całej funkcji.
5. **Unsigned child bounds guard.** Na 2026-11-30 LOW scope 1: konwersja ujemnego child do uint
   nadal odrzuca indeks, zachowując overflow rejection; nie wolno po prostu skasować negative check.
   **Później wdrożone 2026-12-01**, `f1f9c4d`, [scope1](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/REPORT.md).
6. **Floyd root repair.** Na 2026-11-30 warunkowy eksperyment MEDIUM scope 3, nie pierwszy
   rekomendowany krok. Musi odtwarzać identyczny fizyczny prefiks heapu, nie tylko pop order, bo
   Clear notyfikuje według array order; arbitrary Cancel pozostaje ogólną naprawą. **Później
   wdrożone 2026-12-01**, `f1f9c4d`, [raport Floyda](../.repo-backups/benchmarks-history-2026-12-03/floyd-root-2026-12-01/REPORT.md).
   Nie utożsamiać z hole-sifting 10 ani tail transplant 21.
7. **Samplera-free natychmiastowy ingress bez round trip FIFO.** Na 2026-11-30 warunkowy MEDIUM
   scope 3, częstotliwość eligible path niezmierzona. Musi nie mieć starszego head i
   callback/samplera obserwującego kolejkę; w pozostałych przypadkach fallback zachowuje FIFO,
   counters, sekwencje, draws duplikatów i event order. **Później wdrożone 2026-12-01**, `71b68f4`,
   [raport](../.repo-backups/benchmarks-history-2026-12-03/ingress-direct-2026-12-01/REPORT.md).
8. **Pomijanie no-op policy observers, diagnostyka i współdzielenie State.** Na tym etapie osobno
   planowane, a nie nowe odkrycia 25 reviews. Nie wolno zakładać czystości dowolnego
   Source/Policy/wrappera; trzeba jawnie rozpoznać wspieraną instancję/kontrakt. **Później
   ograniczone warianty wdrożone 2026-12-01**,
   [local-five](../.repo-backups/benchmarks-history-2026-12-03/local-five-2026-12-01/REPORT.md) i
   [scope34](../.repo-backups/benchmarks-history-2026-12-03/scope34-2026-12-01/REPORT.md), odpowiednio commity
   `f2e5083a8c70bc55a0c18cc248abb108bc740b67` oraz `cc7d105c0eee00e9f2b324fdc66e1356aa8864d0`.
9. **Skróty source getterów i już należnego send.** Warianty bez jawnego kontraktu pure getter i bez
   mierzonej hit frequency **odłożone/odrzucone w proponowanej ogólnej postaci**. Zmiana kolejności
   lub pominięcie callback-visible odczytu nie może być uznane za lokalne usunięcie zbędnej pracy.
   Późniejsze fabrycznie rozpoznane i jawnie bezpieczne warianty nie są akceptacją dowolnych
   getterów.
10. **Cache przez samplery/notyfikacje/synchroniczną emisję.** **Odrzucone** bez zachowania
    reentrancy: źródło/polityka/Route może zmienić model, slice może urosnąć, slot może zostać
    ponownie użyty; retained pointers i snapshoty stają się nieaktualne. Brak performance wyniku, bo
    nie zaakceptowano usunięcia tych granic semantycznych.
11. **Usuwanie identity/lifetime/generation/active/ID guards.** **Odrzucone** jako skrót zmieniający
    poprawność przy zastąpieniu endpointu, reuse slotu albo starym zdarzeniu. Podobnie callbacks
    przed pompą FIFO, shared mutable CE, porzucanie wymaganych RNG draws, tie breakers lub overflow
    validation. Brak benchmarku uzasadniającego zmianę semantyki.
12. **Zachowanie tego samego timera przy tym samym deadline.** **Odrzucone jako równoważny skrót**,
    bo odnowienie timera ma znaczenie dla identyfikacji i kolejności planowania. Późniejsze RTO
    reschedule odnawia handle/order; nie jest przyjęciem stalego ID/schedule order.
13. **Dowolny poprawny heap zamiast identycznego fizycznego układu.** **Odrzucone** na tym etapie:
    Clear ujawnia kolejność elementów, dlatego samo zachowanie kolejności pop nie wystarcza. Test
    exact layout w local-batch-12 jest celowy, nie test implementacyjnego detalu bez znaczenia.
14. **Wariant 128-bit multiplication zamiast serialization admission division.** Udokumentowana
    alternatywa poprawnego dokładnego testu, ale **niewdrożona w tym bloku**: wybrano prostszy
    sufficient guard i stary fallback z 28. Nie traktować alternatywy jako dodatkowego speedupu.
15. **Globalne byID/handle, arrival/completion maps, event API/queue architecture, parallelization,
    batching lub usuwanie wymaganych eventów.** W review z 2026-11-30 **poza scope 1–5 i odłożone**,
    bez mierzonego zysku. Istniejący plan wymagał najpierw wyczerpania uzasadnionych lokalnych
    optymalizacji. Konkretna zaakceptowana później część globalnego zakresu została wdrożona
    2026-12-02 w `b24a7eeeaf96bda5dd528dc98f22ca295f567489`: slot+generation handles, osobny order,
    RTO reschedule oraz arrival slots. Szczegóły i realne wyniki należą do
    [event-slots](../.repo-backups/benchmarks-history-2026-12-03/event-slots-2026-12-02/RUNBOOK.md), nie do prognoz z 2026-11-30.
    Samo odłożenie nie znaczy przyjęcia parallelization/batching/removal of events.
#### Świadomie zachowane kontrakty i odrzucone uproszczenia reprezentacji

Poniższe kontrakty są potwierdzone odczytem kodu; nie są nowymi zmianami wykonanymi przez audyt ani
osobno zmierzonymi speedupami.

1. **Pełne 5-tuple z SrcPort.** Nie usunięto portu źródłowego na podstawie obecnego założenia jeden
   klient/jedno połączenie. Porty są częścią tożsamości flow, wejścia routingu i uwierzytelniania
   SYN cookie; ich usunięcie zmieniłoby te kontrakty i rozróżnianie połączeń, zamiast tylko
   kompaktować układ. `flowHash` nadal koduje obydwa adresy, oba porty i protokół; cookie nadal
   zapisuje SrcPort oraz DstPort. **Skrót nieprzyjęty, kontrakt zachowany**, brak kampanii timingu
   usunięcia pola. Dowody: [ClientKey](../simulator/model/client-key.go), [flow
   hashing](../simulator/algorithms/hashing.go), [SYN
   cookies](../simulator/protocols/tcp/receiver/syn-cookies.go); delta `202c546` zachowuje oba
   porty.
2. **Stabilny klucz zamiast pointera do przemieszczającego się slice.** Zysk ze wspólnego Key nie
   daje zgody na wskazanie do slotu FIFO/send-buffer/areny, który może zostać nadpisany,
   przeniesiony przy append albo reused. Osobny niezmienny klucz ma lifetime połączenia i może
   przeżyć jego aktywność przez pozostające snapshoty. Borrowed pointery w synchronicznych helperach
   kończą się przed samplerem/reentry; retained record ma własną wartość albo stabilny referent.
   **Nieprzyjęty wariant z nietrwałymi referencjami**, bez przypisanego wyniku wydajności. Dowody:
   [Packet contract](../simulator/model/packet.go), [review
   lifetime](../.repo-backups/benchmarks-history-2026-12-03/local-batch-12-2026-11-30/final-code-review.md), [storage
   report](../.repo-backups/benchmarks-history-2026-12-03/packet-storage-2026-11-30/REPORT.md).
3. **Statystyki per link, nie jeden globalny licznik.** Link/Input/Output zachowują własne fizyczne
   statystyki. Globalne scalenie zniszczyłoby przypisanie zdarzenia do zasobu i obserwację
   strat/duplikatów/topologii; redukcja pól nie byłaby równoważną optymalizacją. Konkretny copy
   aktualizuje `l.stats`, a gdy wymagane również statystyki pierwotnego input ownera. **Kontrakt
   zachowany**, brak osobnego A/B globalnego zamiennika. Dowody: [LinkStats i
   ownership](../simulator/network/link.go), [duplicate
   accounting](../simulator/network/duplication.go).
4. **DuplicatedBytes nie jest pochodną DuplicatedPackets przez stały rozmiar.** Pakiety mają różne
   rozmiary payload/control/opcji, więc nie da się zastąpić sumy bajtów przez count pomnożone przez
   jeden stały rozmiar. Duplikat księguje dokładne `context.sizeBytes` dla danej fizycznej kopii,
   także później odrzuconej przez pełną kolejkę. **Skrót nieprzyjęty, oba liczniki zachowane**, bez
   wyniku benchmarku hipotetycznej utraty informacji. Dowody: [komentarz
   DuplicatedPackets](../simulator/network/link.go), [dodawanie rzeczywistych
   bajtów](../simulator/network/duplication.go), [WireSize](../simulator/model/packet.go).
5. **queue []int i freeSlots []int, nie pointer do stałej tablicy.** Heap queue i freelista mają
   oddzielne długości, capacity i wzrost zależny od liczby zdarzeń; nadal są slice z indeksami, a
   nie `*[N]int`. Zmiana nagłówka na pointer do stałej tablicy wymagałaby innego kontraktu
   pojemności i przechowywania długości, nie stanowi mechanicznego bezkosztowego zmniejszenia.
   **Dotychczasowa reprezentacja zachowana**, brak dowodu pomiarowego na jej zastąpienie. Dowody:
   [pola Engine](../simulator/engine/engine.go), [alokacja/reuse
   slotów](../simulator/engine/event-store.go), [typed heap i tradeoff
   retencji](../.repo-backups/benchmarks-history-2026-12-03/event-buffer-2026-11-29/REPORT.md).

<a id="opt-etap-c"></a>

### Etap C: dalsze zmiany sekwencyjne (2026-12-01 i 2026-12-02)

| Data i czas lokalny | Commit | Zapisany zakres |
| --- | --- | --- |
| 2026-12-01 16:25 | `f1f9c4d` | Scope 1: padding WireSize i warunek indeksu dziecka; naprawa korzenia metodą Floyda |
| 2026-12-01 17:12 | `71b68f4` | Zwalnianie slotu Host i bezpośredni start pustego ingress |
| 2026-12-01 17:40 | `f2e5083` | Pięć lokalnych zmian: eligibility nadawcy, obserwacje, pusty pump, idle egress |
| 2026-12-01 18:09 | `db45eac` | Audyt i reorganizacja pól wewnętrznych struktur całego backendu |
| 2026-12-01 18:36 | `0b99746` | Jawny dispatch dostarczeń kontrolnych zamiast pól callbacków per pakiet |
| 2026-12-01 19:05 | `cc7d105` | Cztery zmiany scope 3–4: ACK, diagnostyka, odczyty polityki, gotowość łącza |
| 2026-12-01 23:03 | `d9115d1` | Pointer WireSize i wąski odczyt SendState |
| 2026-12-02 00:43 | `b24a7ee` | Uchwyt slot/generacja, retiming RTO i sloty arrival |
| 2026-12-02 14:17 | `ac5096d` | TCPState uint8, leniwy SACK i kompaktowe profile sieciowe |
| 2026-12-02 15:53 | `1c2c38e` | HasClient po wskaźniku oraz pozostałe indeksy ścieżki pakietu LB/receiver |

#### OPT-C01 - 2026-12-01: scope 1 — mniej operacji w WireSize i warunku heapa

**Powód i mechanizm.** Dla ograniczonej, nieujemnej liczby bajtów opcji wyrównanie do czterech
bajtów ma postać `(optionBytes+3)&^3`. W `moveEventDown` jeden unsigned bound comparison zachowuje
także odrzucenie ujemnego wyniku przepełnienia indeksu dziecka. Disassembly potwierdza zastąpienie
sześciu operacji arytmetycznych wyrównania przez ADDQ/ANDQ i usunięcie oddzielnego TESTQ/JL z
warunku dziecka.

**Niezmienniki i status.** Zachowano clamping i rozmiary SACK/paddingu, dokładny fizyczny układ
heapa, inverse indices, anulowania oraz kolejność callbacków Clear. Pełne testy, vet i trzy review
przeszły; zgodność 16 CLI/73 checkpoints. BEFORE to czysty `ac7d508`; zmiany scope 1 i późniejsza
naprawa korzenia trafiły do `f1f9c4d`. Raportowe „No commit was created” jest historyczne.

**Wynik.** Pięć naprzemiennych par sustained dało warm 888 893→900 263 PPS (+1,279%), ale wygrywają
trzy pary, przegrywają dwie, a jedna poprawia się aż o 4,529%. Startup −1,562%; cold 20,3806→20,4720
µs (+0,448%). Alokacje bez zmian: cold 96 B/2, warm około 48 B/jeden obiekt na pakiet. Uproszczone
instrukcje są potwierdzone; powtarzalne przyspieszenie całego flow i poprawa GC nie są wykazane.

Źródła: [raport scope 1](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/REPORT.md), [pierwotna
analiza](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/comparison.json),
[codegen](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/codegen/).

#### OPT-C02 - 2026-12-01: ponowne GOMAXPROCS po redukcji alokacji

**Powód i mechanizm badania.** Wynik z 2026-11-27, na kodzie około 42 alokacje i 2248 B/pakiet, nie
może automatycznie ustalać limitu po zejściu do około jednej alokacji i 48 B/pakiet. Po głównym
porównaniu scope 1 uruchomiono wyłącznie final AFTER: po dwa świeże procesy dla 1/2/4/8/16/32, w
kolejności rosnącej i malejącej.

| GOMAXPROCS | Warm PPS | Względem 32 |
| ---: | ---: | ---: |
| 1 | 856 529 | −3,898% |
| 2 | 889 367 | −0,213% |
| 4 | 899 031 | +0,871% |
| 8 | 889 575 | −0,190% |
| 16 | 887 760 | −0,394% |
| 32 | 891 269 | punkt odniesienia |

**Wniosek i status.** P1 przegrywa z P32 w obu rundach mimo bardzo krótkich pauz GC; wzrasta jego
estymowany mark assist. P4 ma najwyższy agregat, lecz przewaga 0,871% i mieszana kolejność w rundach
nie ustalają optimum. Nie zmieniono defaults. Starsze +16,14% dla P1 pozostaje obserwacją innego
źródła, nie ogólną regułą. Absolutnych PPS z różnych dat nie traktować jako sparowanego porównania
kodu.

Źródła: [raport i interpretacja GC](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/REPORT.md), [pełne GOMAXPROCS
wyniki](../.repo-backups/benchmarks-history-2026-12-03/scope1-2026-12-01/gomax-comparison.json).

#### OPT-C03 - 2026-12-01: naprawa korzenia metodą Floyda

**Powód i mechanizm.** Typowe usunięcie minimum może najpierw promować wcześniejsze dzieci do
liścia, a zachowany ostatni element umieścić podczas powrotu w górę. Dwufazowy wariant dotyczy tylko
non-tail root removal. Anulowanie elementu ze środka nadal używa moveEventDown/moveEventUp.

**Niezmienniki i status.** Zachowano dokładny układ heapa, inverse indexes i removal sentinel,
kolejność time/priority/order oraz Clear. Sześć małych literal-layout tests uzupełniło istniejące
testy. Pełne testy, vet, trzy review i 16/73 porównanie przeszły. BEFORE zawiera wcześniejszy scope
1; tylko event-queue.go i testy tego etapu różnią migawki. Zapisano w `f1f9c4d`.

**Wynik.** Jedna świeża para CPU-profiled, bez unprofiled PPS i bez mikrobenchmarku: unia
moveEventDown/moveRootDown ma warm flat 4,71→2,80%, cum 5,53→4,56%, odpowiednio 0,46→0,27 s i
0,54→0,44 s. Nowy helper musi być w unii; zniknięcie kosztu samej starej nazwy zawyżałoby
oszczędność. Pojedynczy profil bez oceny rozrzutu jest diagnostyką lokalnej ścieżki, nie dowodem
przyspieszenia całego programu.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/floyd-root-2026-12-01/REPORT.md), [CPU
porównanie](../.repo-backups/benchmarks-history-2026-12-03/floyd-root-2026-12-01/cpu-comparison.json), [wynik kontroli
metody](../.repo-backups/benchmarks-history-2026-12-03/floyd-root-2026-12-01/result-check.md).

#### OPT-C04 - 2026-12-01: zwolnienie już sprawdzonego slotu Host

**Powód i mechanizm.** Host.complete sprawdził token i posiada cpuWork; ponowne wywołanie
publicznego Take powtarzałoby odczyt/walidację i zwracanie wartości. Prywatne releaseSlot tylko
zeruje slot i odkłada ten sam indeks na free list. Pomiędzy sprawdzeniem i zwolnieniem nie ma
callbacku ani zmiany store. Publiczne Take nadal waliduje i zwraca wartość.

**Niezmienniki i status.** Referencje i slot są zwalniane przed pump/FIFO/HandleWork w tej samej
kolejności. Pełne testy, vet, trzy review i 16/73 zgodność przeszły. Zapisano razem z ingress-direct
w `71b68f4`.

**Wynik.** Jedna profilowana para: warm koszt zwolnienia ma 20→10 ms cum, czyli różnicę jednej 10-ms
próbki. Host.complete flat 70→30 ms, lecz cum 2610→3060 ms głównie przez HandleWork/pump; nie jest
to koszt samego nowego helpera. Profilowane warm PPS 972 733→955 661 (−1,76%), startup +1,15%. Nie
ma potwierdzonego przyspieszenia ani dowodu 50% oszczędności tego małego helpera.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/host-release-2026-12-01/REPORT.md), [źródłowe CPU
attribution](../.repo-backups/benchmarks-history-2026-12-03/host-release-2026-12-01/cpu-comparison.json).

#### OPT-C05 - 2026-12-01: bezpośrednia transmisja na pustym ingress

**Powód i mechanizm.** Wolny ingress bez oczekujących pakietów może rozpocząć transmisję bez dodania
do FIFO, wyszukiwania głowy i jej usuwania. Obie ścieżki korzystają ze wspólnego startTransmission i
istniejącego fizycznego Link; nie usuwa się transmisji ani zdarzenia podróży.

**Niezmienniki i ograniczenia.** Aktywny travel sampler zachowuje FIFO, ponieważ może synchronicznie
odczytać kolejkę lub reentrantnie wysłać pakiet. Brak przygotowanych powiązań randomness zachowuje
stary stan po błędzie. Nie zmienia się kolejność admission, counterów, sequence numbers, ECN, RNG i
duplication scheduling. Oryginał celu dostarczenia pozostaje oddzielony od kopii z przypisanym
wejściem. Testy obejmują reentry, kolejność samplerów, wspólne łącze i zero waiting slots. Pełne
testy/vet/review i 16/73 zgodność przeszły; commit `71b68f4`.

**Wynik.** Jedna profilowana para: poprawnie deduplikowana unia
Input.transmit/Ingress.dispatch/Input.removeHead/startTransmission ma flat 190→60 ms i cum 550→470
ms (5,71→4,80%). Warm profile PPS +6,60%, startup −4,47%. Kierunki są mieszane, pomiar z profilerem
nie dowodzi powtarzalnego zysku throughputu. Nie wykonywano dodatkowego mikrobenchmarku ani profilu
alokacji.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/ingress-direct-2026-12-01/REPORT.md), [CPU union i
komendy](../.repo-backups/benchmarks-history-2026-12-03/ingress-direct-2026-12-01/cpu-comparison.json).

#### OPT-C06 - 2026-12-01: pięć lokalnych optymalizacji scope 1–3

**Powód.** Profil wskazywał odczyty i obsługę kolejek wykonywane także wtedy, gdy wynik był już
określony. Przyjęto pięć konkretnych skrótów, bez ogólnego cache stanu nadawcy:

1. nextPayloadSize pomija odczyt źródła przy zerowym dostępnym cwnd, tylko gdy źródło deklaruje pure
   queries. Wybrano wariant z wcześniejszym sprawdzeniem cwnd; alternatywnej kolejności z drugim
   odczytem źródła nie wdrożono. Reguła pełnego MSS w SACK recovery pozostaje.
2. queueSegment zachowuje już zaplanowane send event przypadające dokładnie teraz. Handler nadal
   ponownie sprawdza aktualny termin i okno; przyszłe zdarzenie można przesunąć wcześniej.
3. Pusty Host.pump wraca przed ustawieniem flagi i defer.
4. observeSender nie buduje obserwacji dla dokładnej instancji wbudowanej None/Reno/Tahoe/NewReno z
   pustym OnSenderState, gdy źródło ma bezpieczne odczyty. CUBIC, własne polityki i wrappery
   zachowują callbacki.
5. Immediate egress omija FIFO i heap gotowych wyjść wyłącznie przy wolnym wyjściu, dostępnym
   budżecie, braku starszych ready heads i nieaktywnym dispatcherze. Travel sampler i
   nieprzygotowana randomness zachowują dawną ścieżkę.

**Niezmienniki i status.** Opcjonalny kontrakt `PayloadQueriesReadOnly() bool` obejmuje
RemainingBytes/NextSendAt: bez RNG, callbacków, planowania i mutacji. Wbudowane finiteStream i
variableStream go spełniają; własne źródła bez deklaracji zachowują liczbę i kolejność odczytów.
Rozpoznawanie konkretnej polityki chroni wrapper przed utratą obserwacji. Egress zachowuje
budget/wakeup accounting, kolejność zdarzeń, liczników i losowań. Pełne testy/vet/trzy review i
16/73 zgodność przeszły. Commit `f2e5083`.

**Wynik.** Jedna para unprofiled: startup +2,64%, warm 899 416→885 749 PPS (−1,52%), całe 20 s
+0,59%. Warm około 48 B/jeden obiekt na pakiet, około 8 model events/pakiet. Osobna CPU para: sender
union cum 1180→890 ms, egress union 720→630 ms, Host.pump 470→460 ms; łącznie deduplikowana wybrana
unia 2370→1980 ms. Samo dispatch 570→10 ms byłoby mylące, bo nowy dispatchImmediate ma 550 ms cum.
Pięć zmian mierzono razem; nie przypisuje się każdej osobnego zysku. Powtarzalny zysk całej
aplikacji nie został wykazany.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/local-five-2026-12-01/REPORT.md), [unprofiled
dane](../.repo-backups/benchmarks-history-2026-12-03/local-five-2026-12-01/runtime-comparison.json), [CPU
union](../.repo-backups/benchmarks-history-2026-12-03/local-five-2026-12-01/cpu-comparison.json).

#### OPT-C07 - 2026-12-01: audyt układu wszystkich wewnętrznych struktur backendu

**Powód i reguła.** Po ograniczeniu alokacji przegląd objął trwały rozmiar i padding stanu całego
backendu, także typów eksportowanych. „Wewnętrzne” oznacza rolę roboczą, nie wyłącznie katalog
internal lub nazwę małą literą. Parser Go i dane typów kompilatora mierzą pola dla gc/amd64; rozmiar
wskaźnika/nagłówka slice/string/interface nie zależy od wielkości wskazywanych danych.

Przejrzano 598 struktur w 350 produkcyjnych plikach. Konwencja to stabilna kolejność malejąco według
rozmiaru, potem alignment przy remisie. Jawna decyzja autora daje pierwszeństwo mniejszemu
paddingowi; żaden porównany nazwany typ nie może urosnąć. Wyjątki alignment: Hub 112→104 B, wsClient
144→136 B, cliRecording 112→104 B i Store 160→152 B względem ścisłego size sorting. Mutex/sync.Once
grupuje się z uwzględnieniem rzeczywistego alignment, także wymagań atomics.

**Zakres i niezmienniki.** Przestawiono 147 struktur. 33 zmniejszają się bezpośrednio, a 54 nazwane
typy po uwzględnieniu osadzania; 100 plików reorganizacji plus mapowania na granicy kontraktu dają
101. Zachowano kolejność 249 schema/contract structs, pięć pomocniczych struktur testów oraz
generyczny workSlot[T], który nie ma jednego uniwersalnego rozmiaru T. Ponowny audyt/dry run
proponuje zero dalszych zmian.

Przejrzano też 384 pliki testów pod kątem positional literals. Spośród 216 takich literals w
produkcji i 798 w testach 19 produkcyjnych wymagało dodania nazw pól; zachowano oryginalną kolejność
ewaluacji. Sześć konwersji bandwidth/loss/duplication w obie strony zastąpiono jawnym mapowaniem
nazw, aby runtime layout mógł się zmienić bez naruszenia schema JSON. Normalized AST comparison
obejmuje wszystkie 101 plików; negatywne fixture'y wykrywają zmianę logiki i błędne podpięcie pola.
Pełne testy, vet, Linux/amd64 CGO=0 build oraz trzy review przeszły; 16 CLI/73 checkpoints bez
różnic. Commit `db45eac`.

| Przykład amd64 | Przed | Po |
| --- | ---: | ---: |
| TCP Sender | 1056 B | 968 B |
| receiveConnection | 360 B | 320 B |
| Link | 848 B | 816 B |
| Host | 464 B | 440 B |
| Egress / Output / Input / Ingress | odpowiednio 200/288/264/264 B | 184/272/248/248 B |
| HistoryRing | 55 328 B | 51 232 B |
| World | 57 064 B | 52 968 B |
| Packet | 48 B | 48 B |

**Wynik i interpretacja.** Potwierdzono sizeof i zachowanie programu; nie jest to pomiar całego RSS
ani sumowalne oszczędności. World zawiera HistoryRing, a inne typy również osadzają mniejsze pola.
Allocator size classes mogą utrzymać tę samą wielkość osobnej alokacji. Jedna para unprofiled dała
startup +2,93%, warm 943 767→990 925 PPS (+5,00%), całe okno +3,96%, bez oceny rozrzutu. Warm
alokacje nadal około 48 B/jeden obiekt na pakiet. Osobna CPU para ma mieszane zmiany gałęzi; nie
potwierdza trafień cache, spadku kosztu GC ani uniwersalnego zysku PPS.

Źródła: [pełny raport](../.repo-backups/benchmarks-history-2026-12-03/struct-layout-2026-12-01/REPORT.md),
[inventory](../.repo-backups/benchmarks-history-2026-12-03/struct-layout-2026-12-01/inventory-with-tests.json), [layout
summary](../.repo-backups/benchmarks-history-2026-12-03/struct-layout-2026-12-01/layout-summary.json), [AST
proof](../.repo-backups/benchmarks-history-2026-12-03/struct-layout-2026-12-01/semantic-comparison-final.json).

#### OPT-C08 - 2026-12-01: typed arrival dispatch zamiast callbacków

**Powód i mechanizm.** Dwa pola funkcji w packetArrivalTarget obciążały każdy oczekujący pakiet TCP,
choć kontrolny ruch potrzebował odrębnych operacji tylko w kilku miejscach. Zastąpiono je wspólnym
receiver slot i jednobajtowym ArrivalEventKind. Kind zero zachowuje TCP delivery, pozostałe wywołują
ArrivalReceiver.HandleArrival. Simulation realizuje pięć operacji: probe request, probe reply przez
return link i ingress, resource report przez return link i ingress. Convenience callback APIs
zostają adapterami.

**Niezmienniki i status.** Konteksty zachowują niemutowalne wartości i oryginalny backend lifetime;
probes także original server pointer. Fizyczne kopie i dalsze hopy współdzielą kontekst bez
konsumowania tokenu i zmiany kind. Counters, ECN, admission, CPU guards i RNG pozostają. BEFORE
obejmuje wcześniejszą konsolidację typu linkPacket, więc ten etap nie przypisuje jej sobie. Nowe
testy porównują callback/packet/event dispatch przy tych samych strumieniach RNG i zdarzeniach;
obejmują invalid descriptors, frozen reports po wymianie kolekcji i ponowne użycie backend ID. Pełne
testy/vet/review i 16/73 zgodność przeszły; commit `0b99746`.

**Potwierdzony layout.** packetArrivalTarget 64→48 B, packetArrival 72→56 B, linkPacket 80→64 B,
ingressPacket 88→72 B, egressPacket 96→80 B, duplicateContext 104→88 B; Link 816→800 B. Osadzonych
oszczędności nie sumuje się. Input/Ingress/Output bez zmiany.

**Wynik.** Cold jedna para 22,526→21,811 µs, nadal 96 B/2 allocations. Dwie przeciwne pary
unprofiled: startup −4,25%, warm 920 369→920 127 PPS (−0,03%), całe okno −2,23%. Nie wykazano warm
speedupu; słabszy startup zachowano jawnie. Warm około 48 B/jeden obiekt na pakiet. Osobny profil
deliver: flat 0,40→1,20%, cum 25,40→24,10%; tag/type assertion wprowadza własny koszt, a szeroka cum
obejmuje downstream. Potwierdzona korzyść dotyczy reprezentacji, nie powtarzalnej poprawy CPU/GC.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/arrival-dispatch-2026-12-01/REPORT.md),
[rozmiary](../.repo-backups/benchmarks-history-2026-12-03/arrival-dispatch-2026-12-01/size-comparison.json), [runtime
aggregate](../.repo-backups/benchmarks-history-2026-12-03/arrival-dispatch-2026-12-01/runtime-pairs-summary.json).

#### OPT-C09 - 2026-12-01: cztery lokalne zmiany scope 3–4

**Powód i mechanizmy.** Kolejny etap wybiera cztery konkretnie uzgodnione ograniczenia powtarzanych
odczytów i powiadomień:

1. Receiver po payload callbacks nadal sprawdza stopped state i oryginalną tożsamość połączenia.
   Immediate data ACK korzysta z acknowledgeCurrent bez drugiego map lookup. Timer/FIN/pozostali
   nadal wchodzą przez walidujące acknowledge. Delayed ACK state resetuje się przed synchronous
   send.
2. Zakończony nested queueSegment może przejąć końcowe odświeżenie wait diagnostics w
   HandlePacket/sendQueuedData. Lokalna flaga jest unieważniana przed późniejszą pracą FIN/SACK. Nie
   powstaje trwały cache, revision field ani opóźniona publikacja; query wewnątrz callbacków widzi
   ten sam stan.
3. Sizing i pacing współdzielą lokalne Policy.State wyłącznie dla dokładnej bezpiecznej wbudowanej
   instancji i źródła pure reads. Idle restart unieważnia początkowe okno. Snapshot nie przechodzi
   przez Source.Sent, packet emission, progress callback ani inną mutację. Własne źródła/polityki
   zachowują count/order odczytów.
4. Link zachowuje ingress/output owner i wywołuje linkReady; produkcja nie alokuje readiness
   closure/method value. Test-only adapter pozostaje. Empty output pomija dispatch tylko bez ready
   packets, budget accounting i wakeup work. Ingress loss accounting nadal poprzedza następną
   transmisję.

**Koszt i niezmienniki.** Dwusłowowy owner interface zastępuje jednosłowowe pole funkcji, więc Link
800→808 B. Kolejkowane pakiety bez zmiany. To jawny koszt per Link, nie oszczędność retained RAM.
Pełne testy/vet/trzy review i 16/73 zgodność przeszły, w tym reentry/removal/replacement/stop,
synchronous replies, custom State/source queries, pacing deadlines i diagnostics w nested wakeup.
BEFORE to `0b99746`; etap zapisano jako `cc7d105`.

**Wynik.** Cold 16,923→16,418 µs (−2,98%), 96 B/2 allocations. Dwie pary AB/BA: startup +1,11%, warm
1 012 277→1 063 934 PPS (+5,10%), całe okna +3,07%. Warm BEFORE w drugiej parze spada do 968 554,
wobec 1 056 001 w pierwszej; aggregate nie dowodzi powtarzalności. Osobne warm CPU unions są
mieszane: ACK 520→580 ms, sender wait/window 290→380 ms, link readiness 1150→1300 ms; startup sender
helpers maleją 510→250 ms. Source/codegen potwierdzają usunięte operacje, pojedynczy profil nie
potwierdza niższego kosztu całej aplikacji.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/scope34-2026-12-01/REPORT.md), [runtime
pairs](../.repo-backups/benchmarks-history-2026-12-03/scope34-2026-12-01/runtime-pairs-summary.json),
[CPU](../.repo-backups/benchmarks-history-2026-12-03/scope34-2026-12-01/cpu-comparison.json).

#### OPT-C10 - 2026-12-01: WireSize przez wskaźnik

**Powód i mechanizm.** W network.TransmitPacket istniał już pointer do pakietu, lecz value receiver
kopiował cały 48-bajtowy Packet. Dodano PacketWireSize(*Packet) z tym samym obliczeniem, a publiczny
value method Packet.WireSize deleguje do helpera. Zachowano method set i wywołania na
nieadresowalnych wartościach.

**Niezmienniki i status.** Rozmiary header/payload, SACK option counts, padding, clamping,
admission, bytes i wirtualny czas pozostają. Pełne testy/vet/trzy review i 16/73 zgodność przeszły.
BEFORE to czysty `cc7d105`, ten etap zmienia dokładnie packet.go i packet_delivery.go. WireSize i
kolejny SendState zapisano razem jako `d9115d1`.

**Potwierdzony codegen i wynik.** W exact frozen binaries znikają trzy 16-bajtowe loads i trzy
stores kopii receivera; helper inline, bez dodatkowego call. Explicit stack reservation 112→104 B,
nie −48 B, bo kompilator współdzieli storage. Packet nadal 48 B; żadna packet heap allocation nie
znika. Cold 22,149→23,812 µs (+7,51%, wolniej), 96 B/2. AB/BA warm 1 033 300→1 078 703 PPS (+4,39%),
ale osobne pary +8,86% i +0,24%. Startup +8,33%, całe okna +6,33%. Potwierdzono usunięcie stack
copy, a nie powtarzalny zysk PPS ani GC. Osobna CPU union TransmitPacket/WireSize: flat 110→30 ms,
cum 1810→1680 ms, z downstream work i małą liczbą próbek.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/wiresize-pointer-2026-12-01/REPORT.md), [adnotowany assembly
proof](../.repo-backups/benchmarks-history-2026-12-03/wiresize-pointer-2026-12-01/assembly-comparison.md), [runtime
pairs](../.repo-backups/benchmarks-history-2026-12-03/wiresize-pointer-2026-12-01/runtime-pairs-summary.json).

#### OPT-C11 - 2026-12-01: wąski odczyt SendState polityki congestion control

**Powód i mechanizm.** Sending potrzebuje okna, next-send deadline i limit flag, nie pełnego
diagnostic State z fazą i progiem. Nowy value SendState ma 24 B wobec State 48 B. Policy i pełna
diagnostyka pozostają zgodne. Shared window i None mają bezpośredni getter; Reno/Tahoe/NewReno/CUBIC
korzystają z shared implementation. Przyszła polityka dodająca pacing musi dostarczyć ten sam
deadline w obu API.

**Guard i niezmienniki.** Optional reader wiąże się raz z instancją factory policy. Przed użyciem
sprawdza się, że nadal jest to ta sama instancja. Replacement/wrapper zachowuje świeży pełny State,
także gdy dziedziczy SendState, ale nadpisuje State. Dynamic type chroni nieporównywalny wrapper
przed niebezpiecznym porównaniem interface values. CUBIC observations, idle restart, SACK Pipe, ECN,
reentry i eligibility reuse zachowują reguły. Codegen potwierdza brak konstruowania phase/full
State, lecz guard używa runtime.ifaceeq przed indirect compact call. To koszt, nie darmowa zamiana.

**Status i koszt pamięci.** Dwa retained policy/reader interfaces powiększają Sender 968→1000 B. Nie
usunięto heap allocation. BEFORE to `cc7d105` plus dwa istniejące pointer-WireSize pliki identyczne
po obu stronach; etap dodaje dziewięć plików źródeł/testów. Pełne testy/vet/trzy review i 22 CLI/73
checkpoints przeszły; commit `d9115d1`.

**Wynik.** AB/BA warm 902 093→923 549 PPS (+2,38%), ale osobne pary +12,54% i −6,65%; spread
przekracza aggregate. Cold 22,014→22,308 µs (+1,34%), nadal 96 B/2. Warm allocation około 48 B/jeden
obiekt. Osobny profil: pełny Reno.State 50→0 ms, nowy accessor 60 ms flat/90 ms cum; union state
readers 50→60 ms flat i 50→90 ms cum, czyli 5,23→9,97 sampled CPU ns/packet cum. Guard/dispatch
zastępuje część pracy. Nie wykazano lokalnej oszczędności CPU, powtarzalnego speedupu ani GC gain;
liczba próbek jest zbyt mała na precyzyjny regresyjny szacunek.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/congestion-send-state-2026-12-01/REPORT.md), [codegen
getterów](../.repo-backups/benchmarks-history-2026-12-03/congestion-send-state-2026-12-01/final-policy-codegen.txt), [codegen
guardu](../.repo-backups/benchmarks-history-2026-12-03/congestion-send-state-2026-12-01/final-send-state-codegen.txt), [niezależny
audyt](../.repo-backups/benchmarks-history-2026-12-03/congestion-send-state-2026-12-01/independent-measurement-audit.md).

#### OPT-C12 - 2026-12-01: Packet32 — eksperyment odrzucony i cofnięty

**Cel i badany wariant.** Packet 48→32 B przez Seq/Ack uint32, Size/ReceiveWindowBytes uint16 i
optional immutable PacketDetails dla SACK oraz górnych słów Seq/ACK. PacketBuilder współdzieli
upper-word pair; logical getters odtwarzają oryginalne uint64, włącznie z ancient aliases, retry z
innej epoki i transferami >4 GiB. Nie dodano PAWS, timestamp negotiation ani packet expiry, bo
zmieniałyby model. Zachowano pełny SYN cookie format i HMAC vectors; wstępna propozycja redesignu
cookies okazała się zbędna.

**Weryfikacja historycznego wariantu.** BEFORE to czysty `d9115d1`. Testy backendu/vet, pięć
frontend MSS tests, trzy review i 22 CLI/73 checkpoints przeszły; istnieją testy wraps,
SACK/RTT/RTO/ECN/FIN, old aliases i immutable epoch metadata. Poprawność eksperymentu nie oznacza
przyjęcia wariantu do bieżącego kodu.

**Potwierdzona korzyść i koszty.** Cold allocation 96→64 B/op, nadal dwa obiekty; warm około 48→32
B/pakiet. PacketDetails ma 72 B logical/80 B allocation class; Sender rośnie 1000→1008 B, Receiver
368→376 B. Allocation-only probe na 10 000 retained packets: first epoch 48→32 B/pakiet; wspólna
niezerowa epoka 48→32,008; SACK-reported ACK 112→112 B i nadal dwa obiekty; inne upper words dla
każdego pakietu 48→112 B i jeden→dwa obiekty. To nie jest uniwersalne −33% całej pamięci.

**Wynik i decyzja.** Warm AB/BA 1 071 052→1 035 362 PPS (−3,33%), obie pary wolniejsze: −6,24% i
−0,43%. Cold 21,747→23,620 µs (+8,61%, wolniej). Niższy allocation rate i część GC counters nie
kompensują braku speedupu ani nie dowodzą niższego całkowitego CPU. Profil nie lokalizuje całego
regresu z pewnością. Wariant następnie cofnięto; dalsza kampania event-slots ponownie zaczyna od
czystego `d9115d1` i Packet 48 B. Nie wpisywać Packet32 do aktywnego planu, przyszłych optymalizacji
ani Future Work. Zachować tylko wyniki jako negatywny rezultat eksperymentu.

Źródła: [historyczny raport](../.repo-backups/benchmarks-history-2026-12-03/packet32-2026-12-01/REPORT.md), [allocation probe
przed](../.repo-backups/benchmarks-history-2026-12-03/packet32-2026-12-01/before-allocation-probe.json), [allocation probe
po](../.repo-backups/benchmarks-history-2026-12-03/packet32-2026-12-01/after-allocation-probe.json), [jawna adnotacja o cofnięciu w
perf_results](../perf-results.md#compact-packet-48---32-b--2026-12-01).

#### OPT-C13 - 2026-12-02: atrybucja Engine.byID jako uzasadnienie większej przebudowy

**Powód i granice dowodu.** Przeanalizowano istniejący warm profile sprzed odrzuconego Packet32, z
matching binary/source `d9115d1`; nie uruchamiano nowego pomiaru. Chodzi o konkretne engine.go
expressions byID, nie o przypisanie całego runtime.map/hash kosztu jednej mapie.

Source-expression union insert scheduleAt, lookup/delete Cancel i delete RunUntil obejmuje 2310
ms/9420 ms sampled CPU =24,52%. Same map runtime helpers i potomkowie wybranych stacks dają 2250
ms=23,89%; różnica 60 ms przypada bezpośrednio call sites. Hash frames 340 ms=3,61% są już w obu
totals i nie wolno ich dodawać. Brak Clear samples nie oznacza zero-cost Clear.

**Wniosek i status.** To mocne uzasadnienie zbadania usunięcia mapy, lecz nie prognoza osiągalnego
+24,52%: replacement musi dekodować uchwyt, sprawdzać generację i membership. Koszty armDataTimer i
byID nakładają się. Wdrożenie i nowy pomiar wspólnego zakresu nastąpiły poniżej.

Źródła: [raport atrybucji](../.repo-backups/benchmarks-history-2026-12-03/byid-attribution-2026-12-02/REPORT.md), [surowa
analiza](../.repo-backups/benchmarks-history-2026-12-03/byid-attribution-2026-12-02/byid-source-attribution.json).

#### OPT-C14 - 2026-12-02: uchwyty zdarzeń, retiming RTO i sloty Link arrival

**Powód.** Po lokalnych optymalizacjach zaakceptowano wspólny większy zakres sekwencyjny. Usuwa dwa
gorące map bookkeeping paths oraz parę cancel+schedule data RTO, zachowując wszystkie zdarzenia i
szczegółowość modelu.

1. EventID koduje slot+1 w low 32 bits i generation w high 32 bits. Lookup sprawdza zakres, cały ID
   i active heap membership. Engine.byID znika. Exhausted generation wyłącza slot zamiast aliasować
   stary handle.
2. Niezależne order uint64 zachowuje time/priority/scheduling order mimo slot reuse i innej
   wielkości uchwytu. Clear unieważnia wszystkie stare handles przed pierwszym owner notification,
   następnie czyści referencje. Zeroed arena zachowuje capacity/generations do zwolnienia engine.
3. RescheduleAfter retime'uje istniejący heap entry, odnawia handle/order i zachowuje
   owner/kind/context/priority. Successful retime nie wysyła discard; caller zapisuje nowy handle.
   Missing handle daje false/fresh schedule, horizon overflow anuluje normalnie. Tylko sender data
   RTO migruje w tym etapie; NewReno PreserveRetransmitTimer pozostaje.
4. Link arrival context trafia do reusable slot, engine niesie nonzero opaque context number. Exact
   EventID ownership chroni przed stale delivery/discard po reuse/reset. Referencje zwalnia się
   przed reentrant receiver callback. Link.arrivalEvents znika; delayed duplicate map
   random.copyEvents pozostaje.

**Koszt pamięci i status.** Event 48→64 B, Engine 136→128 B, Link 808→848 B, nowy arrival slot 72 B;
Packet pozostaje 48 B. sizeof nie obejmuje usuniętych map buckets ani nowych slice backing arrays.
Engine Clear nie zatrzymuje packet/receiver references, lecz zachowuje wyzerowaną capacity; Link
DiscardPending/Retire zwalnia arrival buffers. BEFORE to czysty `d9115d1`, bez Packet32. Commit
`b24a7ee`.

**Poprawność.** Pełne testy/vet/focused integrations i trzy review przeszły; 22 CLI/73 native
checkpoints identyczne. Dedicated tests obejmują forged/stale IDs, generation exhaustion, opposite
order/handle magnitudes, Clear, retime obu kierunków/ties/horizon i reentrant arrival reuse. Jeden
full-suite run trafił istniejący asynchronous live-recording teardown race: osobne 100-repeat
sprawdzenie odtworzyło 2 takie same failures BEFORE i 2 AFTER; final full suite pass. Zachowano
failure logs i audyt, bez zmian niezwiązanego lifecycle.

**Korekta ograniczenia pomiaru.** Pierwszy AFTER osiągnął odziedziczone 200 mln MaxEvents po 15,98
s. Cały niepełny trial/seal zachowano w attempt1-event-limit. Zmieniono tylko wspólny performance
MaxEvents do 5 mld dla obu wariantów; verifier sprawdził resztę pól bez zmian. Następnie od nowa
wykonano cztery świeże procesy B/A/A/B. Nie wybierano pojedynczych zakończonych procesów
nieprawidłowej próby do final aggregate.

**Wynik.** Warm 1 062 960→1 562 923 PPS (+47,03%); pary +47,87% i +46,20%. Startup 1 054 784→1 564
127, całe okna 1 058 872→1 563 525. To wspólny zysk zakresu, bez izolacji wkładu każdej pozycji i
bez uniwersalnego confidence interval. Cold 16,127→14,677 µs (−8,99%), nadal 96 B/2. Warm allocation
pozostaje około 48 B/jeden obiekt; MiB/s 48,660→71,545 i GC cycles/s 17,348→26,049 rosną razem z
wykonanym PPS, a nie z kosztem na pakiet.

Osobny CPU profile: sampled CPU/packet 926,5→661,5 ns (−28,60%); engine scheduling cum union
23,49→14,04%, armDataTimer 2,91→1,25%, Link arrival union 42,17→36,83%. Heap share rośnie
15,46→17,40%, choć jego sampled CPU/packet maleje 143,3→115,1 ns. Zmiana denominatora nie oznacza
regresu. HandleContextEvent trzeba liczyć wraz ze starym HandleEvent, bo część pracy zmieniła nazwę.
Unie nie są sumowalne.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/event-slots-2026-12-02/REPORT.md), [runtime
pairs](../.repo-backups/benchmarks-history-2026-12-03/event-slots-2026-12-02/runtime-pairs-summary.json), [audyt
metody](../.repo-backups/benchmarks-history-2026-12-03/event-slots-2026-12-02/independent-measurement-audit.md), [live cleanup flake
audit](../.repo-backups/benchmarks-history-2026-12-03/event-slots-2026-12-02/live-cleanup-flake-audit.md).

#### OPT-C15 - 2026-12-02: TCPState jako uint8

**Powód i mechanizm.** Rozłączne etapy TCP nie potrzebują 16-bajtowego string header w każdym
stanie. Zero enum oznacza unset, 1..10 to istniejące etapy jako kolejne iota, nie bit flags.
String/JSON zachowują dotychczasowe nazwy; presentation używa jawnego String na granicy
Results/inspection/topology.

**Niezmienniki i status.** Zero nadal serializuje się jako pusty string; JSON null nie zmienia
poprzedniej wartości. Nieznane nazwy, numeric JSON i invalid IDs są odrzucane. Publiczny CloseState
zachowuje field order/JSON keys; private connectionClose/receiveConnection grupują byte obok bools.
Wszystkie przejścia i frontend contract pozostają. Pełne/focused tests, vet i reviews przeszły. Etap
na `b24a7ee` zapisano później w `ac5096d`.

**Wynik i granice.** TCPState 16→1 B, CloseState 48→40 B, connectionClose 128→112 B,
receiveConnection 320→304 B, Sender 1000→984 B. Go1.23.2 allocator nadal zaokrągla odpowiednio
Sender do 1024 B, a receiveConnection do 320 B. sizeof oszczędza inline/array state, lecz nie
gwarantuje zmniejszenia pojedynczej heap allocation. Nie wykonywano performance benchmarku; nie ma
wyniku throughput/GC dla tego etapu.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/tcp-state-byte-2026-12-02/REPORT.md), [layout
przed](../.repo-backups/benchmarks-history-2026-12-03/tcp-state-byte-2026-12-02/before-layout.json), [layout
po](../.repo-backups/benchmarks-history-2026-12-03/tcp-state-byte-2026-12-02/after-layout.json).

#### OPT-C16 - 2026-12-02: leniwy bufor ostatniego raportu SACK

**Powód i mechanizm.** Każde receiveConnection trzymało czteroelementową 64-bajtową tablicę także
bez SACK/gaps. sackRecent staje się pointer, nil przez handshake/disabled SACK/in-order traffic;
first nonempty report alokuje jedną 64 B array, potem ten sam bufor jest używany także po
naprawieniu dziury.

**Niezmienniki i status.** Najpierw buduje się raport lokalnie, potem nadpisuje storage, zachowując
recent block order/merge. Zero count sprawdza się przed slicing nil pointer i daje nil report także
po wcześniejszej alokacji. Każdy wysłany ACK/FIN-ACK nadal dostaje niezależną 64 B kopię; późniejsze
arrivals nie modyfikują packet-in-flight. Escape analysis potwierdza brak escape lokalnej recent
array/include closure i oczekiwane escape storage/snapshots. Testy/vet/trzy review i pięć CLI pairs
przeszły; wcześniejszy TCPState identyczny po obu stronach. Commit `ac5096d`.

**Wynik i granice.** Field 64→8 B, receiveConnection 304→248 B, allocator class 320→256 B.
Połączenie bez raportu mieści się w mniejszej klasie; użycie raportu dodaje 64 B w drugim obiekcie,
czyli 256+64 B. To layout/class evidence, bez measured whole-app memory, throughput czy GC gain. Nie
wykonywano performance benchmarku.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/sack-recent-pointer-2026-12-02/REPORT.md), [CLI
equivalence](../.repo-backups/benchmarks-history-2026-12-03/sack-recent-pointer-2026-12-02/cli-equivalence.json).

#### OPT-C17 - 2026-12-02: network ProfileID uint8 i QueuePolicy uint8

**Powód i mechanizm.** Sześć nazw profili w link runtime i stringowa polityka kolejki powiększały
Config/process state. ProfileID i osobny QueuePolicy są uint8; jedna deterministyczna tabela
scenariusza przechowuje nazwy. Zero oznacza brak profilu, 1..255 obejmuje wszystkie effective link
configs w całym timeline, endpoint classes i client overrides. Więcej niż 255 network-used names
kończy Compile przed Start. CPU/workload-only i unused definitions nie zużywają network IDs.

**Niezmienniki i status.** External names/JSON, RNG keys/draw order, process boundaries i packet
behavior pozostają. BEFORE to rzeczywiste frozen dirty tree na `b24a7ee`, z wcześniejszym
TCPState/lazy-SACK/readability, nie czysty b24a7ee. Pełne testy/vet/trzy review i 22 CLI reports
exact. W 73 checkpoints native config reprezentacja wymaga jawnego projection: observation Config to
teraz scenario.LinkConfig. Projection sprawdza known/required fields i każdą wartość; nie jest
dowolnym ignorowaniem różnic. Commit `ac5096d`.

**Potwierdzony layout.** Config 216→136 B, Link 848→720 B, BandwidthProcessConfig 40→16 B,
LossProcessConfig 64→40 B, DuplicationConfig 32→24 B. Link zawiera pozostałe składniki, więc
oszczędności nie sumują się. Dla 100 201 links (50 000 klientów, 100 backendów i jeden shared
ingress) inline różnica wynosi 12,23 MiB, bez small registry i innych wskazywanych danych; to sizeof
calculation, nie measured peak heap/RSS.

**Wynik.** ABBA startup 1 404 003→1 330 806 PPS (−5,21%), warm 1 284 006→1 375 518 (+7,13%), całe
okna 1 344 009→1 353 162 (+0,68%). Przeciwne fazy i krótka seria nie ustalają reliable speedupu.
Cold 20,210→19,558 µs, 96 B/2. Full-window allocation około 48,13 B/pakiet pozostaje; nie wynika z
tego eliminacja steady packet object. Osobny CPU LinkConfigurationReads cum union 8,48→6,63%.
Potwierdzony zysk to mniejszy trwały stan łączy, bez potwierdzonego whole-flow PPS/GC improvement.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/network-config-byte-2026-12-02/REPORT.md), [network
sizes](../.repo-backups/benchmarks-history-2026-12-03/network-config-byte-2026-12-02/network-sizes.md),
[projection/correctness](../.repo-backups/benchmarks-history-2026-12-03/network-config-byte-2026-12-02/validation/comparison.json).

#### OPT-C18 - 2026-12-02: atrybucja kosztu statystyk

**Powód i granice.** Na istniejącym AFTER warm CPU profile kampanii network-config-byte oszacowano
udział samych statystyk. Nie wykonywano nowej symulacji ani wariantu wyłączającego metryki.
Operational TCP state, RTT/RTO, cwnd, admission, event limits i queue/budget state wykluczono;
helpers współdzielone z protokołem są liczone tylko przez statistics-only ancestor.

Direct leaf/source attribution daje 590/10 250 ms=5,76%: TCP diagnostics/report counters 2,93%, host
utilization/waits/counters 1,76%, network counters/waits 0,88%, payload/report callbacks 0,20%.
Wariant obejmujący siedem dodatkowych helper/runtime samples pod zweryfikowanymi statistics-only
call sites daje 660 ms=6,44%. Zakres 5,76–6,44% to sensitivity reguły attribution, nie confidence
interval. Inline/source-line scheduling i brak samples ograniczają dokładność. Nie oznacza to
możliwego „darmowego +6%” przez usunięcie metryk, a tym bardziej nie uzasadnia ich wyłączenia przy
porównaniu tej samej pracy.

Źródła: [raport attribution](../.repo-backups/benchmarks-history-2026-12-03/network-config-byte-2026-12-02/stats-analysis/REPORT.md),
[pełne dopasowane próbki i
reguły](../.repo-backups/benchmarks-history-2026-12-03/network-config-byte-2026-12-02/stats-analysis/result.json).

#### OPT-C19 - 2026-12-02: HasClient po stabilnym wskaźniku klucza

**Powód i mechanizm.** HasClient wielokrotnie kopiował/hashował całą tuple. Sender.KeyRef i
Client.KeyRef zwracają istniejący immutable heap key. Secondary map pointer→exact Client pozwala
hashować adres. Zachowano `== cl`, więc skopiowany Client współdzielący Sender nie przechodzi
membership check. Normalne Go pointers pozostają żywe przez GC i stack growth; nie zapisuje się
unsafe/uintptr adresów.

**Niezmienniki i koszt.** AddClient usuwa stare membership dopiero po wszystkich walidacjach;
replacement przestaje przechodzić stare delivery guards. Shutdown czyści indeks, route-only clear
zachowuje rejestracje. Value tuple maps nadal obsługują equal key w osobnej alokacji. KeyRef nie
wolno mutować. Drugi indeks kosztuje setup/growth/live references/GC scanning; packet-flow
allocation benchmark nie mierzy tego kosztu utworzenia i całego retained memory.

**Status i poprawność.** BEFORE czysty `ac5096d`, dokładnie pięć zmienionych source/test files.
Pełne testy/vet/trzy review, 22 CLI i 73 native checkpoints strict bez projekcji przeszły. Dedicated
tests obejmują replacement, duplicate rejection, copied client, nil, route clear, shutdown, foreign
value-equal keys i stale delivery. HasClient i następny etap remaining indexes zapisano jako
`1c2c38e`.

**Wynik lokalny i whole-flow.** Fresh CPU HasClient cum 650→430 ms (6,55→4,17%); normalized
50,91→29,23 sampled CPU ns/forwarded packet. Dawne 6,83% jest tylko historycznym profilem, nie fresh
baseline. ABBA unprofiled startup −5,53%, warm 1 438 644→1 447 725 PPS (+0,63%), całe okna 1 457
094→1 420 830 (−2,49%). Cold 21,226→22,738 µs (+7,12%), 96 B/2. Lokalny lookup jest tańszy w
profilu, ale całe flow nie wykazuje clear speedupu. Extra index memory/locality tradeoff i ujemne
wyniki pozostają jawne.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/REPORT.md),
[audyt](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/measurement-audit.md), [runtime
pairs](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/runtime-pairs-summary.json).

#### OPT-C20 - 2026-12-02: ponowny GOMAXPROCS na binariach HasClient

**Powód i metoda.** Ograniczony HasClient local gain i mixed PPS wymagały oddzielenia zmian kodu od
runtime parallelism/GC. Bez nowych production edits/default changes porównano frozen BEFORE/AFTER.
24 świeże procesy po 20 s: po dwa na każdą wersję i P1/2/4/8/16/32; runda 1 limity malejąco B/A,
runda 2 limity i order odwrotnie. Następnie sześć osobnych CPU processes B/A przy P32, P2 oraz P1.
Throughput ranking bierze wyłącznie unprofiled dane.

| P | BEFORE warm Mpackets/s | AFTER warm Mpackets/s | AFTER zakres dwóch procesów |
| ---: | ---: | ---: | ---: |
| 1 | 1,358 | 1,334 | 1,305–1,364 |
| 2 | 1,479 | 1,501 | 1,500–1,501 |
| 4 | 1,335 | 1,388 | 1,251–1,525 |
| 8 | 1,435 | 1,425 | 1,412–1,437 |
| 16 | 1,353 | 1,458 | 1,385–1,531 |
| 32 | 1,477 | 1,408 | 1,292–1,524 |

**Wniosek i status.** P2 jest najrówniejszy i ma najwyższy AFTER mean w tej kampanii, lecz dwa
powtórzenia z nakładającymi się ranges nie dowodzą uniwersalnego optimum. P1 ma lower throughput
mimo AFTER STW pauses tylko 0,226 ms/s. Nie ustanawia się reguły „niższe P jest szybsze” ani nowych
defaults.

**GC attribution.** AFTER visible sampled GC union: P1 4,53%/35,06 CPU ns/packet; P2 3,09%/19,54;
P32 8,05%/55,89. P32 GC before→after 7,33→8,05% zawiera wzrost idle marking 1,09→1,65%; non-idle
CPU/packet maleje 45,81→44,44 ns. Extra map rzeczywiście dodaje references, ale większa szerokość GC
flamegraphu nie dowodzi, że scanning jest głównym problemem. STW nie jest całym GC CPU; P1 nie
pozwala mutatorowi i workerowi wykonywać Go jednocześnie na różnych Ps.

Deduplicated GC union obejmuje marking, transitions, sweep/reclaim i visible write
barriers/blackening, bez blankietowego przypisywania całego runtime. Initial classifier pominął
gcmarknewobject; po review poprawiono wyłącznie analizę i zachowano obie wersje, bez rerun
symulacji. CPU provenance nie ma explicit start/end UTC; chronology opiera się na retained file
timestamps i sequential logs. To ograniczenie dowodu, nie brakujące udawane metadane.

Źródła: [raport](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/gomaxprocs/REPORT.md), [unprofiled
summary](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/gomaxprocs/summary.json), [final GC
classification](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/gomaxprocs/cpu-summary.json),
[audyt](../.repo-backups/benchmarks-history-2026-12-03/hasclient-pointer-2026-12-02/gomaxprocs/measurement-audit.md).

#### OPT-C21 - 2026-12-02: pozostałe hot maps — wspólny packet registry i receiver index

**Powód i granica porównania.** HasClient usunął tylko część tuple hashing. Kolejny etap obejmuje
client/connection/backend/output lookups w admission, CPU completion, delayed delivery i TCP
receiver. BEFORE jest rzeczywistym dirty tree `ac5096d` plus pięć HasClient files; jego 762-file
manifest odpowiada final HasClient AFTER. Nie przypisuje się temu etapowi wcześniejszego HasClient
gain. Sam etap ma 19 changed/added files (762→764 sources/resources), a commit `1c2c38e` ma 23 pliki
i zawiera oba etapy.

**Mechanizm.** `map[*ClientKey]clientRegistration` przechowuje razem aktualny Client, Server,
connectionState i PacketOutput. Zwykła ścieżka używa immutable sender key address; publiczne value
APIs/cold paths zachowują tuple maps. Foreign equal keys używają fallback po wartości bez
zatrzymywania alias addresses. Backend reply rozwiązuje Client przez key pointer. Receiver ma
pointer connection index oraz wspólne register/remove/current helpers; value lookup pozostaje dla
foreign equal key.

**Niezmienniki lifecycle.** Replaced Client nie może pożyczyć nowej trasy przez stary CPU context.
Completion ponownie sprawdza exact registered instance i pierwotny connection pointer. Delayed
packet zachowuje captured output i sprawdza aktualny connection. Registry publikuje trasę przed
routeObserver, aby reentry widziało aktualny stan; po callbacku odczytuje się potrzebny aktualny
connection. Unregistered Route caller zachowuje dawne value state i CPU admission.
ClearConnectionTable czyści route/connection w obu widokach, zachowując rejestrację i output;
Shutdown/receiver cleanup usuwają retained references. Tests obejmują route reentry, stale CPU work,
replacement, captured outputs, foreign pointers, SYN cookies i cleanup.

**Koszt i status.** Nie ma nowych packet allocations ani nowego klucza. Jest dodatkowy index storage
per registered connection i jego GC scanning/locality cost; nie zmierzono footprintu 50 000
klientów. Pełne testy/vet i correctness/quality/final review przeszły, 22 CLI/73 checkpoints strict
equal bez projekcji. Zapisano jako `1c2c38e`; raportowe „uncommitted” opisuje stan przed tym
commitem.

**Final runtime matrix wraz z ujemnym P2.** Początkowa kolejność: P2 B/A, P32 B/A, P32 A/B, P2 A/B.
Jeden AFTER P2 był znacznie wolniejszy; po zauważeniu rozrzutu z góry zadeklarowano dokładnie dwie
dodatkowe pary P2 B/A/A/B i zachowano wszystkie oryginalne dane. Finalnie cztery procesy per version
przy P2 i dwa przy P32, łącznie 240 s unprofiled. Cztery CPU-profile processes wykonano po initial
matrix, przed P2 extension. Wyniki finalne pochodzą z p2-extended-summary, a original summary
pozostaje niezmieniony.

| P | BEFORE warm PPS | AFTER warm PPS | Zmiana | Procesy per version |
| ---: | ---: | ---: | ---: | ---: |
| 2 | 1 591 438 | 1 560 173 | −1,96% | 4 |
| 32 | 1 599 040 | 1 714 119 | +7,20% | 2 |

P2 BEFORE runs: 1 588 160; 1 594 083; 1 597 085; 1 586 424. AFTER: 1 691 709; **1 361 000**; 1 598
723; 1 589 300. Jedna szybka, jedna dużo wolniejsza i dwie prawie niezmienione obserwacje nie
potwierdzają P2 speedupu; przyczyny zmienności nie ustalono. Aggregate −1,96% nie jest statystycznie
ustaloną regresją. P32 BEFORE 1 606 141/1 591 938, AFTER 1 714 568/1 713 670 daje zgodny kierunek w
tej małej kampanii. Całe okna P2 1 551 344→1 541 383, P32 1 603 642→1 713 724. Nie wolno pominąć
wolnego P2 ani przenieść wcześniejszej stabilności HasClient P2 na nową wersję.

**CPU i alokacje.** Generic tuple-map cum union przy P2 8,16%→brak samples, normalized 48,75→0
sampled ns/packet; P32 7,59%→brak samples, 48,24→0. Fast64 lookup share rośnie P2 5,68→6,65%, P32
3,21→8,75%. Map work zmieniła ścieżkę; nie zniknęła, a foreign fallback nadal może się wykonywać.
Independent audit all-lookups CPU/packet: P2 82,686→38,760 ns, P32 68,655→51,132. Total sampled
CPU/packet P2 597,32→582,60, P32 635,21→584,29. To diagnostyka, nie hardware cycles i nie substitute
dla unprofiled throughput.

Steady allocation nadal około 48 B/jeden obiekt/pakiet. Cold jedna para P32 25,278→22,810 µs, 97→96
rounded B/op, nadal dwa obiekty; różnica jednego bajta nie oznacza usunięcia alokacji. GC pauses to
tylko STW, nie całkowity CPU GC.

Źródła: [pełny raport](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/REPORT.md), [final rozszerzony
runtime aggregate](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/matrix/p2-extended-summary.json),
[deklaracja extension i oryginalnych
hashes](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/matrix/p2-repeat-schedule.json), [original
matrix](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/matrix/summary.json), [CPU union
definitions](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/matrix/cpu-summary.json), [niezależny
audyt](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/measurement-review.md).

### Świadomie zachowane rozwiązania i odłożone hipotezy

- **Pełna tożsamość połączenia.** Nie usuwamy `SrcPort` tylko dlatego, że obecny
  workload zwykle ma jedno połączenie na klienta. Klucz służy też hashowaniu,
  mapowaniom i SYN cookies; równa krotka i ta sama instancja klienta są różnymi
  pojęciami. Wskaźnik jest szybkim indeksem znanej instancji, nie nową definicją
  równości publicznego klucza. Wartościowe API i fallback pozostają.
- **Dynamiczne kolejki.** `queue`, `arrivalSlots` i listy wolnych indeksów zostają
  slice'ami. Wskaźnik do tablicy nie usuwa potrzeby przechowania długości,
  pojemności i zmiany rozmiaru. Nie przechowujemy wskaźników do elementów
  rosnących slice'ów przez wywołania, które mogą przenieść backing array.
- **Rozmiar danych nie jest rozmiarem metadanych.** Packet 48 B nie oznacza
  48-bajtowego pakietu na łączu. Łącze respektuje modelowany `WireSize`, a rekord
  pakietu przechowuje metadane. Nie wyliczamy bajtów z samej liczby pakietów.
- **Sampler nie jest z góry głównym bottleneckiem.** Przygotowane powiązanie
  CPU wywołuje `Sample` dla każdego pakietu; nie odtwarza wtedy profilu ani RNG.
  Współdzielenie niezmiennych definicji identycznych samplerów można rozważyć
  osobno, zachowując oddzielne strumienie losowań. Cięższe rozkłady mierzymy,
  zamiast zakładać, że każdy interfejs lub losowanie wymaga przebudowy.
- **Cache heapa: hipoteza, nie zmierzony problem sprzętowy.** `queue` jest
  ciągłą tablicą indeksów. Dostęp `queue[i] → eventSlots[slot] → klucz porównania`
  dodaje zależne odczyty, a zejście po poziomach kopca zmienia lokalność.
  Można porównać trzymanie czasu/priorytetu/kolejności bezpośrednio w elementach
  heapa, ale wtedy rośnie element i koszt jego przesuwania. Nie wdrożono tego
  wariantu i nie potwierdzono miss rate, korzyści ani dominującego ograniczenia.
- **Mikroarchitektura jako kolejny poziom pomiaru.** Chcemy osobno mierzyć
  cykle, instrukcje i IPC na pakiet, L1/L2/L3, TLB, błędne przewidywania skoków
  oraz przestoje. Dotychczasowy pprof pokazuje koszt funkcji; nie zastępuje PMU.
  Dalsze decyzje o lokalności danych powinny wynikać z pomiaru porównawczego,
  a sprzętowe wyjaśnienie z dostępnych liczników. Nie uznano, że wszystkie
  pozostałe lokalne usprawnienia są już matematycznie wyczerpane.
- **Równoległość i zmniejszanie szczegółowości poza bieżącym zakresem.** PDES,
  lock-free kolejki, workery, wiele przebiegów równolegle i shared memory dla RL
  są wyłącznie [Future Work](#future-work-równoległość-i-komunikacja-między-procesami).
  Low/Medium, agregacja segmentów/przepływów i adaptive fidelity należą do
  [osobnej pracy badawczej](#future-work-modele-low-i-medium-oraz-adaptive-fidelity).
  Nie dopisujemy ich do bieżących commitów optymalizacyjnych ani nie wliczamy
  hipotetycznych zysków do wykonanej pracy. Cofnięty Packet 32 B pozostaje
  wyłącznie historią odrzuconego eksperymentu, nie zadaniem do ponownego wdrożenia.

### Efekt od początku kampanii, a nie suma procentów etapów

Porównanie historycznych pomiarów sprzed pierwszej optymalizacji dostarczania
pakietów i po `1c2c38e`, przy `GOMAXPROCS=32`:

| Miara rozgrzanego przepływu | Początek | Po indeksach ścieżki pakietu |
| --- | ---: | ---: |
| Przekazane pakiety / s rzeczywistą | 289 016 | 1 714 119 |
| Logiczne alokacje / przekazany pakiet | 42,0001 | około 1 |
| Alokowane bajty / przekazany pakiet | 2248,01 B | 48,0012 B |
| Cykle GC / s rzeczywistą | 142,81 | 28,80 |
| Pauzy GC / s rzeczywistą | 164,82 ms | 16,46 ms |

Zaobserwowano około **5,93× PPS (+493%)**, **97,6% mniej alokacji na pakiet**
i **97,9% mniej alokowanych bajtów na pakiet**. To nie wynik dodawania zysków
z kolejnych raportów. Helper mikrobenchmarku i kolektor runtime są zgodne po
pominięciu końców linii; scenariusz różni się tylko nieograniczającym starego
pomiaru limitem `MaxEvents` 200 mln → 5 mld. Stały horyzont cold DATA+ACK daje
85 → 2 logiczne alokacje oraz 4544 → 96 B; nie mylić tego z liczbą bloków pprof.

Są to pomiary historyczne z różnych dni, a nie nowa seria naprzemiennych
uruchomień starej i bieżącej wersji. Wynik dotyczy opisanego headless packet
flow z modelem hosta, nie narzutu całej strony, WebSocketów ani zapisu SQL.
Nie porównujemy go bezpośrednio ze starszymi około 700–800 tys. PPS z innych
faz modelu ani nie przenosimy wyniku P32 na P2, inne obciążenia i liczbę klientów.

Źródła: [pierwsza kampania](../.repo-backups/benchmarks-history-2026-12-03/delivery-2026-11-28/REPORT.md),
[ostatnia kampania](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/REPORT.md),
[niezależny audyt pomiarów](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/measurement-review.md).

### Granice aktualnego profilu „pełnego E2E”

`TestPacketCPUProfile` obejmuje wszystkie próbki CPU procesu podczas działania
świata: klient → łącza → LB/CPU/kolejki → backend/CPU/TCP → powrót ACK,
silnik zdarzeń oraz runtime/GC. Rozruch modelu i późniejsza praca mają osobne
okna po 10 s; połączenie plików przez pprof sumuje próbki z zachowaniem ich wag,
nie uśrednia procentów. Przerwa stop/start profilera nie jest częścią pracy modelu.

To pełny profil wykonywania modelu, nie pełen lifecycle aplikacji. Dekodowanie
i kompilacja scenariusza, tworzenie świata, końcowe Stop, UI, HTTP/WebSocket,
Results i PostgreSQL są poza tym pomiarem. Pełny E2E aplikacji z punktu 4 E9
pozostaje osobnym zakresem. Nie mnożymy profilowanych PPS przez udziały gałęzi,
aby przedstawiać je jako niezależne, dokładne czasy jednej operacji.

Kod używany do pomiaru:
[TestPacketCPUProfile](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/helpers/packet-cpu-profile_windows_test.go),
[TestPacketRuntime](../.repo-backups/benchmarks-history-2026-12-03/flow-pointer-index-2026-12-02/helpers/packet-runtime_windows_test.go),
[BenchmarkPacketFlowColdCache](../simulator/internal/simulation/packet-flow-benchmark_windows_test.go).
Helpery profili i runtime są lokalnymi artefaktami, kopiowanymi do zamrożonego
pakietu `internal/simulation` przy budowie binarki pomiarowej; nie są na stałe
nowymi produkcyjnymi plikami tego pakietu. Profile, scenariusze i sumy kontrolne
pozostają w ignorowanym `.repo-backups/benchmarks-history-2026-12-03/`; kod źródłowy odpowiednich optymalizacji
jest w zweryfikowanych commitach wskazanych w rejestrze.

### Uporządkowanie narzędzi pomiarowych — 2026-12-03

Bieżący [katalog benchmarków](../benchmarks/README.md) ma trzy grupy:
packet flow, cykl zdarzenia silnika i granice aplikacyjne CLI/WebSocket.
Wyniki nowych uruchomień trafiają wyłącznie do `benchmarks/results/<run>/`.
51 dawnych kampanii, ich źródła, binarki i wyniki przeniesiono razem do
[archiwum historii](../.repo-backups/benchmarks-history-2026-12-03/README.md).
Zachowano ich zawartość i poprawiono odsyłacze w planie oraz dzienniku pomiarów.

`TestPacketRuntime` i `TestPacketCPUProfile` są od tego dnia stałymi źródłami
testów w `simulator/internal/simulation`, obok mikrobenchmarku DATA+ACK.
W zwykłym uruchomieniu testów pomiar jest pomijany; runner wybiera właściwy
test i przygotowuje katalog wyników. Nie wymaga kopiowania starego harnessu
cykli ani żadnej datowanej kampanii. Wcześniejszy opis lokalnych helperów dotyczy
zamrożonych pomiarów do 2026-12-02. Uporządkowanie narzędzi zachowuje ich zakres
pomiaru i nie jest nowym przyspieszeniem modelu.

### Poprawki po audycie referencji RFC — 2026-12-05

Audyt 10 niezależnych agentów objął 21 cytowanych RFC. Raport i reprodukcje
pozostają lokalnie w `.repo-backups/rfc-audit-2026-12-05/`. Wyniki scalamy po
przyczynie: przypadek NewReno/FIN jest częścią rodziny akceptacji ACK, a przypadki
SACK i PRR po ECN mają wspólną niespójność celu recovery.

- Pure ACK jest akceptowany w całym dodatnim ogłoszonym oknie odbiorczym
  (RFC 9293 §3.10.7.4); zgubiony FIN nie blokuje potwierdzeń naszych danych.
  NewReno wykonuje akcję retransmisji dopiero po obsłudze FIN i przygotowaniu stanu.
- Przy ECN i stracie w jednym flight zachowujemy dotychczasowy `ssthresh`, bez
  ponownego dzielenia. Nieinflacyjna baza klasycznego recovery nie przekracza
  ani tego progu, ani istniejącego okna ECN. PRR liczy budżet według `ssthresh`
  i wraca do niego po recovery (RFC 9937 §6.2/6.4); jawny limit okna pozostaje
  nadrzędnym ustawieniem eksperymentalnym.
- CUBIC wybiera spójny wariant flight-based RFC 9438 §4.6: beta=0.7, osobne
  minima jednego MSS dla `cwnd` i dwóch dla `ssthresh`. Wariant cwnd-based nie
  jest wybrany. Niedostępne źródło bez terminu gotowości zatrzymuje wzrost i epokę.
- Wdrażamy SHOULD NOT RFC 3168 §6.1.1: powtórny pasujący SYN-ACK bez uzgodnienia
  ECN wyłącza ECT na nowych danych, bez resetu numerów bajtów lub pozostałych opcji.
- Wdrażamy SHOULD selekcji SACK z RFC 2018 §4: po merge pamiętamy świeżość
  nadal istniejących zakresów, nie tylko ostatni czteroblokowy raport.
- Pominięte IW dobieramy do MSS według RFC 5681: 4/3/2 segmenty. Dotyczy to
  JSON, DSL, CLI i transportu bez jawnej konfiguracji. Jawne większe IW nadal
  służy eksperymentom. Pominięty próg to `max(65535, 2*MSS)`.
- Konserwatywnie obejmujemy hold ECN przy jednym MSS także naprawy uruchamiane
  przez ACK. Rzeczywiste wygaśnięcie RTO nadal może retransmitować; zbieżne
  deadline'y nie mogą powodować podwójnego wysłania. Wszystkie czasy są wirtualne.
- Tryb tunnel waliduje MSS do 65475 B, pozostałe do 65495 B. Pojedyncza koperta
  IPv4 musi mieścić się w 65535 B także bez modelowania MTU i fragmentacji.
- Dokumentacja jawnie rozróżnia wdrożone SHOULD, ograniczenia i eksperymenty:
  minimum RTO 200 ms, opcjonalny delayed ACK, brak Limited Transmit/pacingu PRR
  i brak logowania nadmiernego wykładnika WS nie są obietnicą pełnego stosu TCP.

Regresje odtwarzają utratę FIN, synchroniczne odpowiedzi, różne cwnd/FlightSize,
SACK+ECN+PRR, pauzy źródła, granice MSS, historię SACK po scaleniu i kolizję
RTO/hold. Poprawki przechodzą code review → poprawki → code quality → poprawki
→ końcowe review; to zmiana poprawności, nie deklaracja przyspieszenia modelu.

## 2026-12-18 — Niezależne pomiary opóźnienia control plane

- `control_plane.report-interval` ustala nominalny rytm pomiarów wymaganych przez
  politykę: dedykowane sondy dla `latency-*`, raporty zasobów dla `load-*`.
  Domyślnie jest to 1 s wirtualna. `static` nie dodaje tych pomiarów.
- Health checks zachowują własny interwał, timeout i progi. Ich wyniki nie
  uruchamiają decyzji latency; timeout sondy kontrolera nie zmienia zdrowia.
- Cel sondy jest jawny (`HealthProbe` / `LatencyProbe`). Transport, sieciowe FIFO
  i CPU pozostają wspólne; nie powstaje uprzywilejowana ścieżka pomiarowa.
- World posiada osobny harmonogram, identyfikatory i obserwacje latency.
  `Requirements.LatencyProbes` jawnie opisuje wymagane wejście polityki.
  `Backend.Probe` pozostaje zdrowiem, `Backend.LatencyProbe` wynikiem pomiaru
  kontrolera. Diagnostyka rozróżnia źródła `probe` oraz `latency-probe`.
- Timeout pomiaru latency jest niezależną stałą `ControlProbeTimeout = 1s`.
  Nie wyprowadzamy go z interwału health, raportowania ani świeżości.
  Maksymalnie jedna nierozstrzygnięta próba na backend; zajęte tyknięcia są
  pomijane. Timeout powstaje przed kolejnym tyknięciem, aby przy równych
  terminach zwolnić poprzednią próbę przed rozpoczęciem nowej.
- Spóźnione i powielone odpowiedzi nadal zużywają zasoby, ale nie rozstrzygają
  starej próby ponownie. Monotoniczne identyfikatory przez cały World oraz
  walidacja życia backendu chronią zastąpionego kontrolera i usunięty backend.
  Awaria fizyczna nie zatrzymuje sondowania; usunięcie zasobu i Stop anulują
  logiczne timery, bez dopisywania fałszywych timeoutów.
- Interwał decyzji pozostaje osobny: zero oznacza reakcję na dostarczony wynik,
  dodatni — decyzje okresowe na podstawie ostatnich dostarczonych danych.
  Health/drain nadal ograniczają wagę zastosowaną bez przenoszenia mapowań.
- Weryfikacja: 10 przebiegów przed/po, po dwa powtórzenia każdej strony.
  Sześć przypadków static/load zachowuje wszystkie wyniki modelu; cztery
  latency zachowują wynik transferów, bajty, przejścia zdrowia i deterministyczność.
  Dodatkowy ruch sond latency jest zamierzoną zmianą, nie niezmiennikiem.
  Pełne testy Go i 1106 testów frontendu przechodzą. Szczegóły, surowe JSON,
  konfiguracje i hashe binariów:
  `.repo-backups/control-latency-decouple-2026-12-18/report.md`.
