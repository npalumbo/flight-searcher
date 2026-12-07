const PRESET_AIRPORTS = [
  { iata: "SVQ", name: "Seville Airport", city: "Seville", country: "ES" },
  { iata: "EZE", name: "Ministro Pistarini International Airport", city: "Buenos Aires", country: "AR" },
  { iata: "JFK", name: "John F. Kennedy International Airport", city: "New York", country: "US" },
  { iata: "LHR", name: "London Heathrow Airport", city: "London", country: "GB" },
  { iata: "MAD", name: "Adolfo Suárez Madrid–Barajas Airport", city: "Madrid", country: "ES" },
  { iata: "CDG", name: "Charles de Gaulle Airport", city: "Paris", country: "FR" },
];

const CURRENCY_SYMBOLS = {
  EUR: "€",
  USD: "$",
  GBP: "£",
};

function addDays(isoDate, delta) {
  const [y, m, d] = isoDate.split("-").map(Number);
  const dt = new Date(Date.UTC(y, m - 1, d + delta));
  return dt.toISOString().slice(0, 10);
}

function todayISO() {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, "0");
  const d = String(now.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

function defaultDates() {
  const dep = addDays(todayISO(), 30);
  const ret = addDays(dep, 14);
  return { dep, ret };
}

const state = {
  view: "home", // "home" | "results"
  tripType: "round-trip", // "round-trip" | "one-way"
  passengers: { adults: 1, children: 0, infants: 0 },
  cabinClass: "ECONOMY",
  cabinLabel: "Economy",
  currency: "EUR",
  origin: { code: "SVQ", label: "Seville" },
  destination: { code: "EZE", label: "Buenos Aires" },
  departureDate: "",
  returnDate: "",

  // Calendar state
  calActiveField: "departure", // "departure" | "return"
  calMonthYear: null, // { year, month } (0-indexed month)
  matrixPrices: {}, // date -> { price, currency, cheapest }

  // Search results state
  loading: false,
  searchController: null,
  rawJourneys: [],
  sortMetadata: null,
  activeTab: "best", // "best" | "cheapest"
  sortBy: "top", // "top" | "price" | "duration" | "departure" | "arrival"
  expandedKeys: new Set(),
  verifyByOfferId: {},
  linksByKey: {},
  linksPromises: {},

  // Filters
  filters: {
    maxStops: "any", // "any" | "0" | "1" | "2"
    airlines: new Set(), // empty = all
    carryOnOnly: false,
    checkedBagOnly: false,
    refundableOnly: false,
    maxPrice: null,
    timeBucket: "any", // "any" | "morning" | "afternoon" | "evening" | "night"
    maxDuration: null,
  },
};

// Elements
const els = {
  appRoot: document.getElementById("appRoot"),
  brandBtn: document.getElementById("brandBtn"),
  currencySelect: document.getElementById("currencySelect"),

  tripTypeBtn: document.getElementById("tripTypeBtn"),
  tripTypeLabel: document.getElementById("tripTypeLabel"),
  tripTypeMenu: document.getElementById("tripTypeMenu"),

  passengersBtn: document.getElementById("passengersBtn"),
  passengersLabel: document.getElementById("passengersLabel"),
  passengersMenu: document.getElementById("passengersMenu"),
  paxAdultsCount: document.getElementById("paxAdultsCount"),
  paxChildrenCount: document.getElementById("paxChildrenCount"),
  paxInfantsCount: document.getElementById("paxInfantsCount"),
  paxDoneBtn: document.getElementById("paxDoneBtn"),

  cabinBtn: document.getElementById("cabinBtn"),
  cabinLabel: document.getElementById("cabinLabel"),
  cabinMenu: document.getElementById("cabinMenu"),

  originInput: document.getElementById("originInput"),
  originDropdown: document.getElementById("originDropdown"),
  destinationInput: document.getElementById("destinationInput"),
  destinationDropdown: document.getElementById("destinationDropdown"),
  swapBtn: document.getElementById("swapBtn"),

  departureBtn: document.getElementById("departureBtn"),
  departureText: document.getElementById("departureText"),
  returnCell: document.getElementById("returnCell"),
  dateDivider: document.getElementById("dateDivider"),
  returnBtn: document.getElementById("returnBtn"),
  returnText: document.getElementById("returnText"),
  depPrevBtn: document.getElementById("depPrevBtn"),
  depNextBtn: document.getElementById("depNextBtn"),
  retPrevBtn: document.getElementById("retPrevBtn"),
  retNextBtn: document.getElementById("retNextBtn"),

  searchBtn: document.getElementById("searchBtn"),

  calendarPopover: document.getElementById("calendarPopover"),
  calTripLabel: document.getElementById("calTripLabel"),
  calResetBtn: document.getElementById("calResetBtn"),
  calDepField: document.getElementById("calDepField"),
  calRetField: document.getElementById("calRetField"),
  calDepValue: document.getElementById("calDepValue"),
  calRetValue: document.getElementById("calRetValue"),
  calPrevMonthBtn: document.getElementById("calPrevMonthBtn"),
  calNextMonthBtn: document.getElementById("calNextMonthBtn"),
  calMonthsGrid: document.getElementById("calMonthsGrid"),
  calStatusText: document.getElementById("calStatusText"),
  calCheapestHint: document.getElementById("calCheapestHint"),
  calDoneBtn: document.getElementById("calDoneBtn"),

  resultsSection: document.getElementById("resultsSection"),
  allFiltersBtn: document.getElementById("allFiltersBtn"),
  airlinesFilterList: document.getElementById("airlinesFilterList"),
  clearAirlinesBtn: document.getElementById("clearAirlinesBtn"),
  filterCarryOn: document.getElementById("filterCarryOn"),
  filterCheckedBag: document.getElementById("filterCheckedBag"),
  filterRefundable: document.getElementById("filterRefundable"),
  maxPriceRange: document.getElementById("maxPriceRange"),
  maxPriceLabel: document.getElementById("maxPriceLabel"),
  maxDurationRange: document.getElementById("maxDurationRange"),
  maxDurationLabel: document.getElementById("maxDurationLabel"),

  loadingBar: document.getElementById("loadingBar"),
  errorBanner: document.getElementById("errorBanner"),
  tabBest: document.getElementById("tabBest"),
  tabCheapest: document.getElementById("tabCheapest"),
  cheapestFromText: document.getElementById("cheapestFromText"),
  resultsHeading: document.getElementById("resultsHeading"),
  resultsSubheading: document.getElementById("resultsSubheading"),
  sortBtn: document.getElementById("sortBtn"),
  sortLabel: document.getElementById("sortLabel"),
  sortMenu: document.getElementById("sortMenu"),
  flightsList: document.getElementById("flightsList"),
  emptyState: document.getElementById("emptyState"),
};

// Formatting helpers
function formatShortDate(iso) {
  if (!iso) return "";
  const [y, m, d] = iso.split("-").map(Number);
  const dt = new Date(Date.UTC(y, m - 1, d));
  return dt.toLocaleDateString("en-GB", {
    weekday: "short",
    day: "numeric",
    month: "short",
    timeZone: "UTC",
  });
}

function formatMoney(amount, currency = state.currency) {
  if (amount == null || Number.isNaN(amount)) return "";
  const sym = CURRENCY_SYMBOLS[currency] || `${currency} `;
  const rounded = Math.round(amount);
  return `${sym}${rounded.toLocaleString("en-US")}`;
}

function formatMoneyExact(amount, currency = state.currency) {
  if (amount == null || Number.isNaN(amount)) return "";
  const sym = CURRENCY_SYMBOLS[currency] || `${currency} `;
  return `${sym}${Number(amount).toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

function formatDuration(minutes) {
  if (!minutes || minutes <= 0) return "—";
  const hrs = Math.floor(minutes / 60);
  const mins = minutes % 60;
  if (hrs === 0) return `${mins} min`;
  if (mins === 0) return `${hrs} hr${hrs > 1 ? "s" : ""}`;
  return `${hrs} hr${hrs > 1 ? "s" : ""} ${mins} min`;
}

function formatClock(isoDateTime) {
  if (!isoDateTime) return "--:--";
  const idx = isoDateTime.indexOf("T");
  if (idx === -1) return isoDateTime.slice(0, 5);
  return isoDateTime.slice(idx + 1, idx + 6);
}

function dayDiff(startISO, endISO) {
  if (!startISO || !endISO) return 0;
  const s = startISO.slice(0, 10);
  const e = endISO.slice(0, 10);
  const [sy, sm, sd] = s.split("-").map(Number);
  const [ey, em, ed] = e.split("-").map(Number);
  const ms = Date.UTC(ey, em - 1, ed) - Date.UTC(sy, sm - 1, sd);
  return Math.round(ms / 86400000);
}

function escapeHTML(str) {
  return String(str ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

// Popover management
function closeAllPopovers(except = null) {
  const panels = [
    els.tripTypeMenu,
    els.passengersMenu,
    els.cabinMenu,
    els.originDropdown,
    els.destinationDropdown,
    els.calendarPopover,
    els.sortMenu,
    ...document.querySelectorAll(".filter-popover"),
  ];
  for (const el of panels) {
    if (el && el !== except) {
      el.classList.add("hidden");
    }
  }
}

document.addEventListener("click", (e) => {
  if (
    !e.target.closest(".dropdown-wrap") &&
    !e.target.closest(".field-box") &&
    !e.target.closest(".dates-group") &&
    !e.target.closest(".calendar-popover") &&
    !e.target.closest(".filter-chip-wrap")
  ) {
    closeAllPopovers();
  }
});

// UI sync
function syncSearchUI() {
  els.originInput.value = state.origin.label;
  els.destinationInput.value = state.destination.label;

  els.tripTypeLabel.textContent = state.tripType === "round-trip" ? "Round trip" : "One way";
  els.calTripLabel.textContent = els.tripTypeLabel.textContent;
  els.returnCell.classList.toggle("hidden", state.tripType === "one-way");
  els.dateDivider.classList.toggle("hidden", state.tripType === "one-way");
  els.calRetField.classList.toggle("hidden", state.tripType === "one-way");

  const totalPax = state.passengers.adults + state.passengers.children + state.passengers.infants;
  els.passengersLabel.textContent = String(totalPax);
  els.paxAdultsCount.textContent = String(state.passengers.adults);
  els.paxChildrenCount.textContent = String(state.passengers.children);
  els.paxInfantsCount.textContent = String(state.passengers.infants);

  els.cabinLabel.textContent = state.cabinLabel;

  if (state.departureDate) {
    els.departureText.textContent = formatShortDate(state.departureDate);
    els.departureText.classList.remove("placeholder");
    els.calDepValue.textContent = formatShortDate(state.departureDate);
  } else {
    els.departureText.textContent = "Departure";
    els.departureText.classList.add("placeholder");
    els.calDepValue.textContent = "Departure";
  }

  if (state.returnDate) {
    els.returnText.textContent = formatShortDate(state.returnDate);
    els.returnText.classList.remove("placeholder");
    els.calRetValue.textContent = formatShortDate(state.returnDate);
  } else {
    els.returnText.textContent = "Return";
    els.returnText.classList.add("placeholder");
    els.calRetValue.textContent = "Return";
  }

  els.appRoot.classList.toggle("view-home", state.view === "home");
  els.appRoot.classList.toggle("view-results", state.view === "results");
  els.resultsSection.classList.toggle("hidden", state.view !== "results");
}

// Airport Autocomplete
function setupAirportField(inputEl, dropdownEl, targetKey) {
  let timer = null;

  const renderOptions = (airports) => {
    if (!airports.length) {
      dropdownEl.innerHTML = `<div class="ac-item"><span class="ac-sub">No matching airports</span></div>`;
      dropdownEl.classList.remove("hidden");
      return;
    }
    dropdownEl.innerHTML = airports
      .map(
        (ap) => `
      <button type="button" class="ac-item" data-iata="${escapeHTML(ap.iata)}" data-city="${escapeHTML(ap.city || ap.name)}">
        <div>
          <div class="ac-main">${escapeHTML(ap.city || ap.name)}</div>
          <div class="ac-sub">${escapeHTML(ap.name)}${ap.country ? `, ${escapeHTML(ap.country)}` : ""}</div>
        </div>
        <span class="ac-code">${escapeHTML(ap.iata)}</span>
      </button>
    `
      )
      .join("");
    dropdownEl.classList.remove("hidden");
  };

  inputEl.addEventListener("focus", () => {
    closeAllPopovers(dropdownEl);
    inputEl.select();
    renderOptions(PRESET_AIRPORTS);
  });

  inputEl.addEventListener("input", () => {
    clearTimeout(timer);
    const q = inputEl.value.trim();
    if (q.length < 2) {
      renderOptions(PRESET_AIRPORTS);
      return;
    }
    timer = setTimeout(async () => {
      try {
        const res = await fetch(`/api/airports?q=${encodeURIComponent(q)}`);
        if (!res.ok) return;
        const json = await res.json();
        const airports = json?.data?.[0]?.airports || [];
        renderOptions(airports.slice(0, 10));
      } catch {
        // Ignore transient typing cancellation
      }
    }, 220);
  });

  dropdownEl.addEventListener("click", (e) => {
    const item = e.target.closest(".ac-item[data-iata]");
    if (!item) return;
    const code = item.dataset.iata;
    const city = item.dataset.city;
    state[targetKey] = { code, label: `${city} (${code})` };
    dropdownEl.classList.add("hidden");
    syncSearchUI();
    if (state.view === "results") {
      runFlightSearch();
    }
  });

  inputEl.addEventListener("keydown", (e) => {
    if (e.key !== "Enter") return;
    const raw = inputEl.value.trim();
    const match = raw.match(/\b([A-Za-z]{3})\b/);
    if (match) {
      const code = match[1].toUpperCase();
      state[targetKey] = { code, label: raw.includes("(") ? raw : code };
      dropdownEl.classList.add("hidden");
      syncSearchUI();
      if (state.view === "results") {
        runFlightSearch();
      }
    }
  });
}

// Calendar Popover (2 months side-by-side, Monday-first)
function openCalendar(field) {
  state.calActiveField = field;
  if (!state.calMonthYear) {
    const base = state.departureDate || addDays(todayISO(), 1);
    const [y, m] = base.split("-").map(Number);
    state.calMonthYear = { year: y, month: m - 1 };
  }
  closeAllPopovers(els.calendarPopover);
  els.calendarPopover.classList.remove("hidden");
  renderCalendar();
  maybeFetchMatrix();
}

function renderCalendar() {
  els.calDepField.classList.toggle("active", state.calActiveField === "departure");
  els.calRetField.classList.toggle("active", state.calActiveField === "return");

  const { year, month } = state.calMonthYear;
  const secondYear = month === 11 ? year + 1 : year;
  const secondMonth = (month + 1) % 12;

  els.calMonthsGrid.innerHTML = [renderMonth(year, month), renderMonth(secondYear, secondMonth)].join("");

  if (state.tripType === "round-trip" && state.departureDate && state.returnDate) {
    const days = dayDiff(state.departureDate, state.returnDate);
    els.calStatusText.textContent = `Showing ${days} day trip in ${state.currency}`;
  } else if (state.departureDate && state.tripType === "one-way") {
    els.calStatusText.textContent = `One-way departure on ${formatShortDate(state.departureDate)}`;
  } else {
    els.calStatusText.textContent =
      state.calActiveField === "return" ? "Select return date" : "Select departure date";
  }

  const hasMatrix = Object.keys(state.matrixPrices).length > 0;
  els.calCheapestHint.classList.toggle("hidden", !hasMatrix);
}

function renderMonth(year, month) {
  const firstDay = new Date(Date.UTC(year, month, 1));
  const title = firstDay.toLocaleDateString("en-US", { month: "long", year: "numeric", timeZone: "UTC" });
  const daysInMonth = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
  // Convert Sunday=0..Saturday=6 into Monday=0..Sunday=6
  const startOffset = (firstDay.getUTCDay() + 6) % 7;
  const today = todayISO();
  const maxDate = addDays(today, 330);

  let cells = "";
  for (let i = 0; i < startOffset; i++) {
    cells += `<span></span>`;
  }
  for (let d = 1; d <= daysInMonth; d++) {
    const iso = `${year}-${String(month + 1).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
    const disabled = iso < today || iso > maxDate;
    const isStart = iso === state.departureDate;
    const isEnd = state.tripType === "round-trip" && iso === state.returnDate;
    const inRange =
      state.tripType === "round-trip" &&
      state.departureDate &&
      state.returnDate &&
      iso > state.departureDate &&
      iso < state.returnDate;

    const classes = ["cal-day"];
    if (isStart || isEnd) classes.push("selected");
    else if (inRange) classes.push("in-range");

    const mp = state.matrixPrices[iso];
    const priceHTML =
      mp && mp.price != null
        ? `<span class="cal-day-price ${mp.cheapest ? "cheapest" : ""}">${formatMoney(mp.price, mp.currency)}</span>`
        : "";

    cells += `<button type="button" class="${classes.join(" ")}" data-date="${iso}" ${disabled ? "disabled" : ""}>
      <span class="cal-day-num">${d}</span>
      ${priceHTML}
    </button>`;
  }

  return `
    <div class="cal-month">
      <div class="cal-month-title">${escapeHTML(title)}</div>
      <div class="cal-weekdays">
        <span>M</span><span>T</span><span>W</span><span>T</span><span>F</span><span>S</span><span>S</span>
      </div>
      <div class="cal-days">${cells}</div>
    </div>
  `;
}

async function maybeFetchMatrix() {
  if (!state.origin.code || !state.destination.code) return;
  const probeDate = state.departureDate || addDays(todayISO(), 30);
  const legs = [{ origin: state.origin.code, destination: state.destination.code, date: probeDate, direction: "OUTBOUND" }];
  if (state.tripType === "round-trip") {
    legs.push({
      origin: state.destination.code,
      destination: state.origin.code,
      date: state.returnDate || addDays(probeDate, 7),
      direction: "INBOUND",
    });
  }
  try {
    const res = await fetch("/api/matrix", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        legs,
        adults: state.passengers.adults,
        children: state.passengers.children,
        infants: state.passengers.infants,
        currency: state.currency,
        flexDays: 3,
      }),
    });
    if (!res.ok) return; // Matrix is enterprise-only and may return 403 on sandbox
    const json = await res.json();
    const m = json?.data?.[0];
    if (!m?.cells) return;
    const byDate = {};
    const cheapestDate = m.cheapest?.outboundDate;
    for (const c of m.cells) {
      if (!c.success || c.price == null) continue;
      const existing = byDate[c.outboundDate];
      if (!existing || c.price < existing.price) {
        byDate[c.outboundDate] = {
          price: c.price,
          currency: c.currency || state.currency,
          cheapest: c.outboundDate === cheapestDate,
        };
      }
    }
    state.matrixPrices = byDate;
    if (!els.calendarPopover.classList.contains("hidden")) {
      renderCalendar();
    }
  } catch {
    // Optional enhancement; ignore errors
  }
}

// Search & SSE Streaming
async function runFlightSearch() {
  if (!state.origin.code || !state.destination.code) {
    showError("Please choose both an origin and a destination airport.");
    return;
  }

  if (!state.departureDate) {
    const defs = defaultDates();
    state.departureDate = defs.dep;
    if (state.tripType === "round-trip" && !state.returnDate) {
      state.returnDate = defs.ret;
    }
  }
  if (state.tripType === "round-trip" && (!state.returnDate || state.returnDate < state.departureDate)) {
    state.returnDate = addDays(state.departureDate, 7);
  }

  state.view = "results";
  syncSearchUI();
  closeAllPopovers();

  if (state.searchController) {
    state.searchController.abort();
  }
  state.searchController = new AbortController();

  state.loading = true;
  state.rawJourneys = [];
  state.sortMetadata = null;
  state.expandedKeys.clear();
  state.verifyByOfferId = {};
  state.linksByKey = {};
  clearError();
  els.loadingBar.classList.remove("hidden");
  renderResults();

  const legs = [
    {
      origin: state.origin.code,
      destination: state.destination.code,
      date: state.departureDate,
      direction: "OUTBOUND",
    },
  ];
  if (state.tripType === "round-trip") {
    legs.push({
      origin: state.destination.code,
      destination: state.origin.code,
      date: state.returnDate,
      direction: "INBOUND",
    });
  }

  const reqBody = {
    legs,
    adults: state.passengers.adults,
    children: state.passengers.children,
    infants: state.passengers.infants,
    cabinClass: state.cabinClass,
    currency: state.currency,
    country: state.currency === "USD" ? "US" : state.currency === "GBP" ? "GB" : "ES",
  };

  try {
    const res = await fetch("/api/rates/stream", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(reqBody),
      signal: state.searchController.signal,
    });

    if (!res.ok) {
      const errJson = await res.json().catch(() => null);
      throw new Error(errJson?.error?.description || errJson?.error?.message || `HTTP ${res.status}`);
    }

    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = "";

    const handleSSEBlock = (block) => {
      const lines = block.split(/\r?\n/);
      let eventName = "message";
      const dataLines = [];
      for (const line of lines) {
        if (!line || line.startsWith(":")) continue;
        if (line.startsWith("event:")) {
          eventName = line.slice(6).trim();
        } else if (line.startsWith("data:")) {
          dataLines.push(line.slice(5).trimStart());
        }
      }
      if (!dataLines.length) return;
      const rawData = dataLines.join("\n");
      const payload = JSON.parse(rawData);

      if (eventName === "error") {
        throw new Error(payload?.error?.description || payload?.message || "Stream search failed");
      }

      const batches = payload?.data || [];
      if (batches.length > 0) {
        const merged = [];
        for (const batch of batches) {
          if (batch.sortMetadata) {
            state.sortMetadata = batch.sortMetadata;
          }
          if (Array.isArray(batch.journeys)) {
            merged.push(...batch.journeys);
          }
        }
        if (eventName === "rates-complete") {
          state.rawJourneys = merged;
        } else if (merged.length > 0) {
          state.rawJourneys = mergeJourneys(state.rawJourneys, merged);
        }
        initializeFilterBounds();
        renderResults();
      } else if (eventName === "rates-complete" && state.rawJourneys.length === 0) {
        renderResults();
      }
    };

    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      let sep;
      while ((sep = buffer.indexOf("\n\n")) !== -1) {
        const block = buffer.slice(0, sep);
        buffer = buffer.slice(sep + 2);
        if (block.trim()) handleSSEBlock(block);
      }
    }
    if (buffer.trim()) {
      handleSSEBlock(buffer);
    }
  } catch (err) {
    if (err.name === "AbortError") return;
    showError(err.message || "Unable to fetch flights from Nuitee.");
  } finally {
    state.loading = false;
    els.loadingBar.classList.add("hidden");
    renderResults();
  }
}

function mergeJourneys(existing, incoming) {
  const byKey = new Map();
  for (const j of existing) byKey.set(j.journeyKey, j);
  for (const j of incoming) byKey.set(j.journeyKey, j);
  return Array.from(byKey.values());
}

// Journey helpers
function primaryOffer(journey) {
  return journey.cheapestOffer || journey.offers?.[0] || null;
}

function journeyPrice(journey) {
  return primaryOffer(journey)?.pricing?.display?.total ?? Number.POSITIVE_INFINITY;
}

function journeyCurrency(journey) {
  return primaryOffer(journey)?.pricing?.display?.currency || state.currency;
}

function outboundSegments(journey) {
  const segs = journey.segments || [];
  const out = segs.filter((s) => s.direction === "OUTBOUND");
  return out.length > 0 ? out : segs;
}

function inboundSegments(journey) {
  return (journey.segments || []).filter((s) => s.direction === "INBOUND");
}

function outboundDurationMinutes(journey) {
  const outLeg = (journey.legDurations || []).find((l) => l.direction === "OUTBOUND");
  if (outLeg?.duration?.minutes) return outLeg.duration.minutes;
  if (journey.totalDuration?.minutes) return journey.totalDuration.minutes;
  return outboundSegments(journey).reduce((acc, s) => acc + (s.duration?.minutes || 0), 0);
}

function totalDurationMinutes(journey) {
  if (journey.totalDuration?.minutes) return journey.totalDuration.minutes;
  return (journey.segments || []).reduce((acc, s) => acc + (s.duration?.minutes || 0), 0);
}

function outboundStopCount(journey) {
  const segs = outboundSegments(journey);
  const techStops = segs.reduce((acc, s) => acc + (s.stopCount || 0), 0);
  return Math.max(0, segs.length - 1) + techStops;
}

function outboundConnections(journey) {
  const conns = journey.connections || [];
  const outConns = conns.filter((c) => c.direction === "OUTBOUND");
  return outConns.length > 0 ? outConns : conns;
}

function bestScore(journey, minPrice, maxPrice, minDur, maxDur) {
  const p = journeyPrice(journey);
  const d = totalDurationMinutes(journey);
  const s = outboundStopCount(journey);
  const pNorm = maxPrice > minPrice ? (p - minPrice) / (maxPrice - minPrice) : 0;
  const dNorm = maxDur > minDur ? (d - minDur) / (maxDur - minDur) : 0;
  return pNorm * 0.65 + dNorm * 0.25 + Math.min(s, 3) * 0.1;
}

function initializeFilterBounds() {
  if (!state.rawJourneys.length) return;
  const prices = state.rawJourneys.map(journeyPrice).filter(Number.isFinite);
  const durs = state.rawJourneys.map(totalDurationMinutes).filter((n) => n > 0);

  const maxP = Math.ceil(Math.max(...prices, 100) / 50) * 50;
  const maxD = Math.ceil(Math.max(...durs, 120) / 30) * 30;

  els.maxPriceRange.max = String(maxP);
  if (state.filters.maxPrice == null || state.filters.maxPrice > maxP) {
    els.maxPriceRange.value = String(maxP);
  }
  els.maxDurationRange.max = String(maxD);
  if (state.filters.maxDuration == null || state.filters.maxDuration > maxD) {
    els.maxDurationRange.value = String(maxD);
  }

  // Populate airlines checklist
  const airlinesMap = new Map();
  for (const j of state.rawJourneys) {
    for (const seg of j.segments || []) {
      const code = seg.carrier?.marketingCode;
      const name = seg.carrier?.marketingName || code;
      if (code && !airlinesMap.has(code)) {
        airlinesMap.set(code, name);
      }
    }
  }
  els.airlinesFilterList.innerHTML = Array.from(airlinesMap.entries())
    .sort((a, b) => a[1].localeCompare(b[1]))
    .map(
      ([code, name]) => `
      <label class="check-row">
        <input type="checkbox" class="airline-check" value="${escapeHTML(code)}" ${
        state.filters.airlines.has(code) ? "checked" : ""
      } />
        <span>${escapeHTML(name)} (${escapeHTML(code)})</span>
      </label>
    `
    )
    .join("");
}

function getFilteredAndSortedJourneys() {
  const f = state.filters;
  let list = state.rawJourneys.filter((j) => {
    const offer = primaryOffer(j);
    if (!offer) return false;

    const stops = outboundStopCount(j);
    if (f.maxStops !== "any" && stops > Number(f.maxStops)) return false;

    if (f.airlines.size > 0) {
      const codes = new Set((j.segments || []).map((s) => s.carrier?.marketingCode).filter(Boolean));
      const match = Array.from(codes).some((c) => f.airlines.has(c));
      if (!match) return false;
    }

    if (f.carryOnOnly && !offer.baggage?.hasCarryOnBag) return false;
    if (f.checkedBagOnly && !offer.baggage?.hasCheckedBag) return false;
    if (f.refundableOnly && !offer.terms?.refundable) return false;

    if (f.maxPrice != null && journeyPrice(j) > f.maxPrice) return false;
    if (f.maxDuration != null && totalDurationMinutes(j) > f.maxDuration) return false;

    if (f.timeBucket !== "any") {
      const depClock = formatClock(outboundSegments(j)[0]?.departureTime);
      const hour = Number(depClock.slice(0, 2));
      if (f.timeBucket === "morning" && !(hour >= 5 && hour < 12)) return false;
      if (f.timeBucket === "afternoon" && !(hour >= 12 && hour < 18)) return false;
      if (f.timeBucket === "evening" && !(hour >= 18 && hour < 24)) return false;
      if (f.timeBucket === "night" && !(hour >= 0 && hour < 5)) return false;
    }
    return true;
  });

  if (!list.length) return list;

  const prices = list.map(journeyPrice);
  const durs = list.map(totalDurationMinutes);
  const minP = Math.min(...prices);
  const maxP = Math.max(...prices);
  const minD = Math.min(...durs);
  const maxD = Math.max(...durs);

  const effectiveSort = state.activeTab === "cheapest" && state.sortBy === "top" ? "price" : state.sortBy;

  list.sort((a, b) => {
    switch (effectiveSort) {
      case "price":
        return journeyPrice(a) - journeyPrice(b);
      case "duration":
        return totalDurationMinutes(a) - totalDurationMinutes(b);
      case "departure":
        return (outboundSegments(a)[0]?.departureTime || "").localeCompare(outboundSegments(b)[0]?.departureTime || "");
      case "arrival": {
        const aSegs = outboundSegments(a);
        const bSegs = outboundSegments(b);
        return (aSegs[aSegs.length - 1]?.arrivalTime || "").localeCompare(bSegs[bSegs.length - 1]?.arrivalTime || "");
      }
      case "top":
      default:
        return bestScore(a, minP, maxP, minD, maxD) - bestScore(b, minP, maxP, minD, maxD);
    }
  });

  return list;
}

function updateFilterChipStates() {
  const f = state.filters;
  const setActive = (name, active, text) => {
    const chip = document.querySelector(`.filter-chip[data-filter="${name}"]`);
    if (!chip) return;
    chip.classList.toggle("active", active);
    const label = chip.querySelector(".chip-label");
    if (label && text) label.textContent = text;
  };

  setActive("stops", f.maxStops !== "any", f.maxStops === "0" ? "Nonstop" : f.maxStops === "any" ? "Stops" : `≤ ${f.maxStops} stop${f.maxStops === "1" ? "" : "s"}`);
  setActive("airlines", f.airlines.size > 0, f.airlines.size > 0 ? `Airlines (${f.airlines.size})` : "Airlines");
  const bagCount = (f.carryOnOnly ? 1 : 0) + (f.checkedBagOnly ? 1 : 0) + (f.refundableOnly ? 1 : 0);
  setActive("bags", bagCount > 0, bagCount > 0 ? `Bags (${bagCount})` : "Bags");
  setActive("price", f.maxPrice != null, f.maxPrice != null ? `Up to ${formatMoney(f.maxPrice)}` : "Price");
  setActive("times", f.timeBucket !== "any", f.timeBucket !== "any" ? `Times: ${f.timeBucket}` : "Times");
  setActive("duration", f.maxDuration != null, f.maxDuration != null ? `Under ${formatDuration(f.maxDuration)}` : "Duration");
}

function renderResults() {
  if (state.view !== "results") return;

  updateFilterChipStates();
  const list = getFilteredAndSortedJourneys();

  // Best / Cheapest tabs
  els.tabBest.classList.toggle("active", state.activeTab === "best");
  els.tabCheapest.classList.toggle("active", state.activeTab === "cheapest");

  const metaPrice = state.sortMetadata?.price?.price;
  const metaCurr = state.sortMetadata?.price?.currency || state.currency;
  const cheapestJourney = state.rawJourneys.length
    ? state.rawJourneys.reduce((best, cur) => (journeyPrice(cur) < journeyPrice(best) ? cur : best), state.rawJourneys[0])
    : null;
  const cheapestVal = metaPrice ?? (cheapestJourney ? journeyPrice(cheapestJourney) : null);

  if (cheapestVal != null && Number.isFinite(cheapestVal)) {
    els.cheapestFromText.innerHTML = `<small>from</small>${escapeHTML(formatMoney(cheapestVal, metaCurr))}`;
  } else {
    els.cheapestFromText.textContent = "";
  }

  const totalPax = state.passengers.adults + state.passengers.children + state.passengers.infants;
  els.resultsHeading.textContent =
    state.activeTab === "cheapest" ? "Cheapest departing flights" : "Top departing flights";
  els.resultsSubheading.textContent = `${list.length} option${list.length === 1 ? "" : "s"} · Prices include required taxes + fees for ${totalPax} passenger${totalPax === 1 ? "" : "s"}. Optional charges and bag fees may apply.`;

  if (state.loading && list.length === 0) {
    els.flightsList.innerHTML = "";
    els.emptyState.classList.add("hidden");
    return;
  }

  if (!state.loading && list.length === 0) {
    els.flightsList.innerHTML = "";
    els.emptyState.classList.remove("hidden");
    return;
  }

  els.emptyState.classList.add("hidden");

  const minDisplayedPrice = Math.min(...list.map(journeyPrice));
  const tripLabel = state.tripType === "round-trip" ? "round trip" : "one way";

  els.flightsList.innerHTML = list
    .map((j) => renderFlightRow(j, minDisplayedPrice, tripLabel))
    .join("");
}

function renderFlightRow(journey, minPrice, tripLabel) {
  const offer = primaryOffer(journey);
  const outSegs = outboundSegments(journey);
  const firstOut = outSegs[0];
  const lastOut = outSegs[outSegs.length - 1];
  const carrier = firstOut?.carrier || {};
  const logoURL = carrier.marketingLogo || "";
  const marketingNames = Array.from(new Set(outSegs.map((s) => s.carrier?.marketingName || s.carrier?.marketingCode).filter(Boolean)));
  const operatingNames = Array.from(
    new Set(
      outSegs
        .map((s) => s.carrier?.operatingName)
        .filter((name) => name && !marketingNames.includes(name))
    )
  );

  const depTime = formatClock(firstOut?.departureTime);
  const arrTime = formatClock(lastOut?.arrivalTime);
  const plusDays = dayDiff(firstOut?.departureTime, lastOut?.arrivalTime);
  const plusHTML = plusDays > 0 ? `<span class="day-plus">+${plusDays}</span>` : "";

  const durText = formatDuration(outboundDurationMinutes(journey));
  const routeText = `${firstOut?.originCode || state.origin.code}–${lastOut?.destinationCode || state.destination.code}`;

  const stopCount = outboundStopCount(journey);
  const conns = outboundConnections(journey);
  const stopTitle = stopCount === 0 ? "Nonstop" : `${stopCount} stop${stopCount > 1 ? "s" : ""}`;
  let stopSub = "";
  let hasLongOrOvernight = false;
  if (stopCount > 0 && conns.length > 0) {
    if (conns.length === 1) {
      stopSub = `${formatDuration(conns[0].duration?.minutes)} ${conns[0].arrivalAirportCode}`;
    } else {
      stopSub = conns.map((c) => c.arrivalAirportCode).join(", ");
    }
    hasLongOrOvernight = conns.some((c) => c.overnight || (c.duration?.minutes || 0) >= 360 || c.changeAirport);
  }

  const price = journeyPrice(journey);
  const curr = journeyCurrency(journey);
  const isCheapestClass = journey.isCheapest || price <= minPrice * 1.05;
  const expanded = state.expandedKeys.has(journey.journeyKey);

  const logoHTML = logoURL
    ? `<img class="airline-logo" src="${escapeHTML(logoURL)}" alt="${escapeHTML(carrier.marketingName || carrier.marketingCode)}" onerror="this.style.display='none';this.nextElementSibling.style.display='flex'" /><span class="airline-fallback" style="display:none">${escapeHTML(carrier.marketingCode || "✈")}</span>`
    : `<span class="airline-fallback">${escapeHTML(carrier.marketingCode || "✈")}</span>`;

  return `
    <div class="flight-row ${expanded ? "expanded" : ""}" data-journey-key="${escapeHTML(journey.journeyKey)}">
      <div class="flight-summary" role="button" tabindex="0" aria-expanded="${expanded}">
        <div class="airline-logo-wrap">${logoHTML}</div>

        <div>
          <div class="col-primary">${escapeHTML(depTime)} – ${escapeHTML(arrTime)}${plusHTML}</div>
          <div class="col-secondary">
            ${escapeHTML(marketingNames.join(", ") || "Airline")}
            ${operatingNames.length ? ` · Operated by ${escapeHTML(operatingNames.join(", "))}` : ""}
          </div>
        </div>

        <div class="duration-col">
          <div class="col-primary">${escapeHTML(durText)}</div>
          <div class="col-secondary">${escapeHTML(routeText)}</div>
        </div>

        <div class="stops-col">
          <div class="col-primary">${escapeHTML(stopTitle)}${hasLongOrOvernight ? `<span class="warn-icon" title="Long or overnight layover">⚠</span>` : ""}</div>
          <div class="col-secondary">${escapeHTML(stopSub)}</div>
        </div>

        <div class="price-col">
          <div class="price-val ${isCheapestClass ? "best-price" : ""}">${escapeHTML(formatMoney(price, curr))}</div>
          <div class="price-sub">${escapeHTML(tripLabel)}</div>
        </div>

        <button class="chevron-btn" type="button" aria-label="Toggle flight details">⌄</button>
      </div>

      ${expanded ? renderFlightDetails(journey, offer) : ""}
    </div>
  `;
}

function renderFlightDetails(journey, offer) {
  const outSegs = outboundSegments(journey);
  const inSegs = inboundSegments(journey);
  const conns = journey.connections || [];
  const amenitiesBySeg = new Map((offer?.segmentAmenities || []).map((sa) => [sa.segmentKey, sa]));
  const faresBySeg = new Map((offer?.segmentFares || []).map((sf) => [sf.segmentKey, sf]));

  const renderLeg = (title, segs, dir) => {
    if (!segs.length) return "";
    const legConns = conns.filter((c) => c.direction === dir);
    let html = `<div class="leg-block"><span class="leg-badge">${escapeHTML(title)}</span>`;
    segs.forEach((seg, idx) => {
      const sa = amenitiesBySeg.get(seg.segmentKey);
      const sf = faresBySeg.get(seg.segmentKey);
      const amenities = (sa?.amenities || []).filter((a) => a.available);
      html += `
        <div class="segment-item">
          <div class="segment-line">
            ${escapeHTML(formatClock(seg.departureTime))} ${escapeHTML(seg.originCode)} (${escapeHTML(seg.originName || seg.originCode)})
            → ${escapeHTML(formatClock(seg.arrivalTime))} ${escapeHTML(seg.destinationCode)} (${escapeHTML(seg.destinationName || seg.destinationCode)})
          </div>
          <div class="segment-meta">
            Travel time: ${escapeHTML(formatDuration(seg.duration?.minutes))} ·
            ${escapeHTML(seg.carrier?.marketingName || seg.carrier?.marketingCode)} ${escapeHTML(seg.carrier?.marketingCode || "")}${escapeHTML(seg.flight?.marketingNumber || "")}
            ${sa?.aircraftType ? ` · ${escapeHTML(sa.aircraftType)}` : ""}
            ${sf?.cabin ? ` · ${escapeHTML(sf.cabin)}` : ""}
          </div>
          ${
            amenities.length
              ? `<div class="amenity-pills">${amenities
                  .map((a) => `<span class="amenity-pill">${escapeHTML(a.name)}${a.chargeable ? " (paid)" : ""}</span>`)
                  .join("")}</div>`
              : ""
          }
        </div>
      `;
      if (idx < segs.length - 1) {
        const c = legConns[idx];
        if (c) {
          const isLong = c.overnight || (c.duration?.minutes || 0) >= 360 || c.changeAirport;
          html += `<div class="layover-banner ${isLong ? "long" : ""}">
            ${escapeHTML(formatDuration(c.duration?.minutes))} layover in ${escapeHTML(c.arrivalAirportName || c.arrivalAirportCode)} (${escapeHTML(c.arrivalAirportCode)})
            ${c.overnight ? " · Overnight layover" : ""}
            ${c.changeAirport ? ` · Airport change (${escapeHTML(c.arrivalAirportCode)} → ${escapeHTML(c.departureAirportCode)})` : ""}
          </div>`;
        }
      }
    });
    html += `</div>`;
    return html;
  };

  const bag = offer?.baggage || {};
  const terms = offer?.terms || {};
  const priceDisplay = offer?.pricing?.display;
  const verifyState = state.verifyByOfferId[offer?.offerId];
  const linksState = state.linksByKey[journey.journeyKey];

  const canBookingLinks = outSegs.length === 1 && inSegs.length <= 1;
  const primaryAirlineLink = pickPrimaryBookingLink(linksState?.data?.data, outSegs[0]?.carrier?.marketingName);

  const airlineBtnHTML = !canBookingLinks
    ? `<button type="button" class="secondary-btn airline-link-btn" disabled title="Direct airline links are only supported for nonstop flights (1 segment per direction)">Book on airline ↗</button><span class="action-hint">Nonstop only</span>`
    : primaryAirlineLink
      ? `<a class="secondary-btn airline-link-btn" href="${escapeHTML(primaryAirlineLink.url)}" target="_blank" rel="noopener noreferrer">Book on ${escapeHTML(primaryAirlineLink.providerName)} ↗</a>`
      : `<button type="button" class="secondary-btn airline-link-btn" data-journey-key="${escapeHTML(journey.journeyKey)}">${linksState?.loading ? "Loading airline link..." : "Book on airline ↗"}</button>`;

  return `
    <div class="flight-details">
      ${renderLeg("Outbound", outSegs, "OUTBOUND")}
      ${inSegs.length ? renderLeg("Return", inSegs, "INBOUND") : ""}

      <div class="offer-meta-grid">
        <div class="offer-meta-card">
          <strong>Fare & Price Breakdown</strong>
          <div>Fare family: ${escapeHTML(offer?.fare?.family || "Standard")}${offer?.fare?.seatsRemaining ? ` · ${offer.fare.seatsRemaining} seats left` : ""}</div>
          <div>Base: ${escapeHTML(formatMoneyExact(priceDisplay?.base, priceDisplay?.currency))} · Taxes & fees: ${escapeHTML(formatMoneyExact((priceDisplay?.taxes || 0) + (priceDisplay?.fees || 0), priceDisplay?.currency))}</div>
        </div>
        <div class="offer-meta-card">
          <strong>Baggage</strong>
          <div>Carry-on: ${bag.hasCarryOnBag ? "Included" : "Not included / extra fee"} · Checked bag: ${bag.hasCheckedBag ? "Included" : "Extra fee"}</div>
          ${bag.included?.length ? `<div>${bag.included.map((b) => escapeHTML(b.description || b.bagType)).join(" · ")}</div>` : ""}
        </div>
        <div class="offer-meta-card">
          <strong>Conditions</strong>
          <div>${terms.refundable ? "Refundable" : "Non-refundable"} · ${terms.changeable ? "Changes allowed" : "Changes not allowed"}</div>
          ${terms.summary?.length ? `<div>${terms.summary.map((s) => escapeHTML(s.message)).join(" · ")}</div>` : ""}
        </div>
      </div>

      <div class="details-actions">
        <button type="button" class="primary-pill-btn verify-offer-btn" data-offer-id="${escapeHTML(offer?.offerId || "")}">
          ${verifyState?.loading ? "Verifying..." : "Verify live price & terms"}
        </button>
        ${airlineBtnHTML}
      </div>

      ${renderVerifyResult(verifyState)}
      ${renderBookingLinksResult(linksState)}
    </div>
  `;
}

function renderVerifyResult(v) {
  if (!v || v.loading) return "";
  if (v.error) {
    return `<div class="verify-box err">${escapeHTML(v.error)}</div>`;
  }
  const item = v.data?.data?.[0];
  if (!item) return "";
  const j = item.journey;
  const changes = item.changes;
  const hasPriceChange = changes?.priceChanged;
  return `
    <div class="verify-box ${hasPriceChange ? "warn" : ""}">
      <strong>Verified with provider:</strong>
      Live price ${escapeHTML(formatMoneyExact(j.pricing?.display?.total, j.pricing?.display?.currency))}
      · ${j.terms?.refundable ? "Refundable" : "Non-refundable"}
      · ${j.terms?.changeable ? "Changeable" : "Not changeable"}
      ${changes?.messages?.length ? `<div>${changes.messages.map((m) => escapeHTML(m)).join(" · ")}</div>` : ""}
    </div>
  `;
}

function renderBookingLinksResult(l) {
  if (!l || l.loading) return "";
  if (l.error) {
    return `<div class="verify-box err">${escapeHTML(l.error)}</div>`;
  }
  const links = l.data?.data || [];
  if (!links.length) {
    return `<div class="verify-box warn">No direct airline booking links available for this flight.</div>`;
  }
  return `
    <div class="verify-box">
      <strong>Airline booking links:</strong>
      <div class="airline-links-list">
        ${links
          .map(
            (item) =>
              `<a class="airline-link-pill" href="${escapeHTML(item.url)}" target="_blank" rel="noopener noreferrer">
                <span>${escapeHTML(item.providerName)}${item.fareName ? ` · ${escapeHTML(item.fareName)}` : ""}</span>
                <strong>${escapeHTML(formatMoney(item.price?.amount, item.price?.currency))} ↗</strong>
              </a>`
          )
          .join("")}
      </div>
    </div>
  `;
}

async function handleVerifyOffer(offerId) {
  if (!offerId) return;
  state.verifyByOfferId[offerId] = { loading: true };
  renderResults();
  try {
    const res = await fetch("/api/verify", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ offerId }),
    });
    const json = await res.json();
    if (!res.ok) {
      throw new Error(json?.error?.description || json?.error?.message || `HTTP ${res.status}`);
    }
    state.verifyByOfferId[offerId] = { data: json };
  } catch (err) {
    state.verifyByOfferId[offerId] = { error: err.message };
  }
  renderResults();
}

function pickPrimaryBookingLink(links, marketingName) {
  if (!Array.isArray(links) || links.length === 0) return null;
  if (marketingName) {
    const target = marketingName.toLowerCase();
    const matched = links.find((l) => l.providerName && target.includes(l.providerName.toLowerCase()));
    if (matched) return matched;
  }
  return links[0];
}

function fetchBookingLinks(journeyKey) {
  if (state.linksPromises[journeyKey]) {
    return state.linksPromises[journeyKey];
  }

  const journey = state.rawJourneys.find((j) => j.journeyKey === journeyKey);
  if (!journey) return Promise.resolve(null);

  const outSegs = outboundSegments(journey);
  const inSegs = inboundSegments(journey);
  if (outSegs.length !== 1 || inSegs.length > 1) {
    return Promise.resolve(null);
  }

  const segments = [
    {
      direction: "OUTBOUND",
      originCode: outSegs[0].originCode,
      destinationCode: outSegs[0].destinationCode,
      departureTime: outSegs[0].departureTime,
      carrier: { marketingCode: outSegs[0].carrier?.marketingCode },
      flight: { marketingNumber: outSegs[0].flight?.marketingNumber },
    },
  ];
  if (inSegs[0]) {
    segments.push({
      direction: "INBOUND",
      originCode: inSegs[0].originCode,
      destinationCode: inSegs[0].destinationCode,
      departureTime: inSegs[0].departureTime,
      carrier: { marketingCode: inSegs[0].carrier?.marketingCode },
      flight: { marketingNumber: inSegs[0].flight?.marketingNumber },
    });
  }

  state.linksByKey[journeyKey] = { loading: true };
  renderResults();

  const market = state.currency === "USD" ? "US" : state.currency === "GBP" ? "GB" : "ES";
  const promise = (async () => {
    try {
      const res = await fetch("/api/booking-links", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          market,
          parameters: state.passengers,
          segments,
        }),
      });
      const json = await res.json();
      if (!res.ok) {
        throw new Error(json?.error?.description || json?.error?.message || `HTTP ${res.status}`);
      }
      state.linksByKey[journeyKey] = { data: json };
      return json;
    } catch (err) {
      state.linksByKey[journeyKey] = { error: err.message };
      return null;
    } finally {
      delete state.linksPromises[journeyKey];
      renderResults();
    }
  })();

  state.linksPromises[journeyKey] = promise;
  return promise;
}

async function handleBookingLinks(journeyKey) {
  const existing = state.linksByKey[journeyKey]?.data?.data;
  const journey = state.rawJourneys.find((j) => j.journeyKey === journeyKey);
  const marketingName = journey ? outboundSegments(journey)[0]?.carrier?.marketingName : "";
  const ready = pickPrimaryBookingLink(existing, marketingName);
  if (ready?.url) {
    window.open(ready.url, "_blank", "noopener,noreferrer");
    return;
  }

  // Open tab without severing opener beforehand so the browser allows navigating once the URL arrives.
  const popup = window.open("", "_blank");
  if (popup && popup.document) {
    popup.document.title = "Redirecting to airline…";
    popup.document.body.innerHTML =
      '<p style="font-family:system-ui,sans-serif;padding:24px;color:#3c4043">Fetching direct airline booking link…</p>';
  }

  const json = await fetchBookingLinks(journeyKey);
  const link = pickPrimaryBookingLink(json?.data, marketingName);
  if (link?.url && popup && !popup.closed) {
    popup.location.replace(link.url);
  } else if (popup && !popup.closed) {
    popup.close();
  }
}

function showError(msg) {
  els.errorBanner.textContent = msg;
  els.errorBanner.classList.remove("hidden");
}

function clearError() {
  els.errorBanner.textContent = "";
  els.errorBanner.classList.add("hidden");
}

// Event Wiring
els.brandBtn.addEventListener("click", () => {
  if (state.searchController) state.searchController.abort();
  state.view = "home";
  syncSearchUI();
});

els.currencySelect.addEventListener("change", () => {
  state.currency = els.currencySelect.value;
  state.matrixPrices = {};
  if (state.view === "results") {
    runFlightSearch();
  }
});

// Trip type dropdown
els.tripTypeBtn.addEventListener("click", (e) => {
  e.stopPropagation();
  const willOpen = els.tripTypeMenu.classList.contains("hidden");
  closeAllPopovers(els.tripTypeMenu);
  els.tripTypeMenu.classList.toggle("hidden", !willOpen);
});

els.tripTypeMenu.addEventListener("click", (e) => {
  const btn = e.target.closest("[data-trip]");
  if (!btn) return;
  state.tripType = btn.dataset.trip;
  els.tripTypeMenu.querySelectorAll(".menu-item").forEach((m) => m.classList.toggle("active", m === btn));
  els.tripTypeMenu.classList.add("hidden");
  syncSearchUI();
  if (state.view === "results") runFlightSearch();
});

// Passengers popover
els.passengersBtn.addEventListener("click", (e) => {
  e.stopPropagation();
  const willOpen = els.passengersMenu.classList.contains("hidden");
  closeAllPopovers(els.passengersMenu);
  els.passengersMenu.classList.toggle("hidden", !willOpen);
});

els.passengersMenu.addEventListener("click", (e) => {
  const btn = e.target.closest("[data-pax]");
  if (!btn) return;
  const type = btn.dataset.pax;
  const delta = Number(btn.dataset.delta);
  const next = state.passengers[type] + delta;
  if (type === "adults" && (next < 1 || next > 9)) return;
  if (type !== "adults" && (next < 0 || next > 8)) return;
  state.passengers[type] = next;
  if (state.passengers.infants > state.passengers.adults) {
    state.passengers.infants = state.passengers.adults;
  }
  syncSearchUI();
});

els.paxDoneBtn.addEventListener("click", () => {
  els.passengersMenu.classList.add("hidden");
  if (state.view === "results") runFlightSearch();
});

// Cabin dropdown
els.cabinBtn.addEventListener("click", (e) => {
  e.stopPropagation();
  const willOpen = els.cabinMenu.classList.contains("hidden");
  closeAllPopovers(els.cabinMenu);
  els.cabinMenu.classList.toggle("hidden", !willOpen);
});

els.cabinMenu.addEventListener("click", (e) => {
  const btn = e.target.closest("[data-cabin]");
  if (!btn) return;
  state.cabinClass = btn.dataset.cabin;
  state.cabinLabel = btn.dataset.label;
  els.cabinMenu.querySelectorAll(".menu-item").forEach((m) => m.classList.toggle("active", m === btn));
  els.cabinMenu.classList.add("hidden");
  syncSearchUI();
  if (state.view === "results") runFlightSearch();
});

// Swap origin & destination
els.swapBtn.addEventListener("click", () => {
  const tmp = state.origin;
  state.origin = state.destination;
  state.destination = tmp;
  state.matrixPrices = {};
  syncSearchUI();
  if (state.view === "results") runFlightSearch();
});

// Airport autocomplete
setupAirportField(els.originInput, els.originDropdown, "origin");
setupAirportField(els.destinationInput, els.destinationDropdown, "destination");

// Date triggers & steppers
els.departureBtn.addEventListener("click", (e) => {
  e.stopPropagation();
  openCalendar("departure");
});

els.returnBtn.addEventListener("click", (e) => {
  e.stopPropagation();
  openCalendar("return");
});

els.depPrevBtn.addEventListener("click", () => {
  if (!state.departureDate) return;
  const candidate = addDays(state.departureDate, -1);
  if (candidate < todayISO()) return;
  state.departureDate = candidate;
  syncSearchUI();
  runFlightSearch();
});

els.depNextBtn.addEventListener("click", () => {
  if (!state.departureDate) return;
  state.departureDate = addDays(state.departureDate, 1);
  if (state.tripType === "round-trip" && state.returnDate && state.returnDate < state.departureDate) {
    state.returnDate = addDays(state.departureDate, 1);
  }
  syncSearchUI();
  runFlightSearch();
});

els.retPrevBtn.addEventListener("click", () => {
  if (!state.returnDate) return;
  const candidate = addDays(state.returnDate, -1);
  if (state.departureDate && candidate < state.departureDate) return;
  state.returnDate = candidate;
  syncSearchUI();
  runFlightSearch();
});

els.retNextBtn.addEventListener("click", () => {
  if (!state.returnDate) return;
  state.returnDate = addDays(state.returnDate, 1);
  syncSearchUI();
  runFlightSearch();
});

// Calendar interactions
els.calDepField.addEventListener("click", () => {
  state.calActiveField = "departure";
  renderCalendar();
});

els.calRetField.addEventListener("click", () => {
  state.calActiveField = "return";
  renderCalendar();
});

els.calResetBtn.addEventListener("click", () => {
  state.departureDate = "";
  state.returnDate = "";
  state.calActiveField = "departure";
  syncSearchUI();
  renderCalendar();
});

els.calPrevMonthBtn.addEventListener("click", () => {
  let { year, month } = state.calMonthYear;
  month -= 1;
  if (month < 0) {
    month = 11;
    year -= 1;
  }
  state.calMonthYear = { year, month };
  renderCalendar();
});

els.calNextMonthBtn.addEventListener("click", () => {
  let { year, month } = state.calMonthYear;
  month += 1;
  if (month > 11) {
    month = 0;
    year += 1;
  }
  state.calMonthYear = { year, month };
  renderCalendar();
});

els.calMonthsGrid.addEventListener("click", (e) => {
  const dayBtn = e.target.closest(".cal-day[data-date]");
  if (!dayBtn || dayBtn.disabled) return;
  const date = dayBtn.dataset.date;

  if (state.tripType === "one-way") {
    state.departureDate = date;
    state.returnDate = "";
  } else if (state.calActiveField === "departure" || !state.departureDate || date < state.departureDate) {
    state.departureDate = date;
    if (state.returnDate && state.returnDate < date) {
      state.returnDate = "";
    }
    state.calActiveField = "return";
  } else {
    state.returnDate = date;
    state.calActiveField = "departure";
  }
  syncSearchUI();
  renderCalendar();
});

els.calDoneBtn.addEventListener("click", () => {
  els.calendarPopover.classList.add("hidden");
  if (state.view === "results") {
    runFlightSearch();
  }
});

// Search CTA
els.searchBtn.addEventListener("click", runFlightSearch);

// Filter chips & popovers
document.querySelectorAll(".filter-chip").forEach((chip) => {
  chip.addEventListener("click", (e) => {
    e.stopPropagation();
    const panel = document.getElementById(`filterPanel-${chip.dataset.filter}`);
    if (!panel) return;
    const willOpen = panel.classList.contains("hidden");
    closeAllPopovers(panel);
    panel.classList.toggle("hidden", !willOpen);
  });
});

document.querySelectorAll('input[name="stopsFilter"]').forEach((el) => {
  el.addEventListener("change", () => {
    state.filters.maxStops = el.value;
    renderResults();
  });
});

els.airlinesFilterList.addEventListener("change", (e) => {
  const cb = e.target.closest(".airline-check");
  if (!cb) return;
  if (cb.checked) state.filters.airlines.add(cb.value);
  else state.filters.airlines.delete(cb.value);
  renderResults();
});

els.clearAirlinesBtn.addEventListener("click", () => {
  state.filters.airlines.clear();
  els.airlinesFilterList.querySelectorAll(".airline-check").forEach((c) => {
    c.checked = false;
  });
  renderResults();
});

els.filterCarryOn.addEventListener("change", () => {
  state.filters.carryOnOnly = els.filterCarryOn.checked;
  renderResults();
});

els.filterCheckedBag.addEventListener("change", () => {
  state.filters.checkedBagOnly = els.filterCheckedBag.checked;
  renderResults();
});

els.filterRefundable.addEventListener("change", () => {
  state.filters.refundableOnly = els.filterRefundable.checked;
  renderResults();
});

els.maxPriceRange.addEventListener("input", () => {
  const val = Number(els.maxPriceRange.value);
  const max = Number(els.maxPriceRange.max);
  if (val >= max) {
    state.filters.maxPrice = null;
    els.maxPriceLabel.textContent = "All prices";
  } else {
    state.filters.maxPrice = val;
    els.maxPriceLabel.textContent = formatMoney(val);
  }
  renderResults();
});

document.querySelectorAll('input[name="timesFilter"]').forEach((el) => {
  el.addEventListener("change", () => {
    state.filters.timeBucket = el.value;
    renderResults();
  });
});

els.maxDurationRange.addEventListener("input", () => {
  const val = Number(els.maxDurationRange.value);
  const max = Number(els.maxDurationRange.max);
  if (val >= max) {
    state.filters.maxDuration = null;
    els.maxDurationLabel.textContent = "Any";
  } else {
    state.filters.maxDuration = val;
    els.maxDurationLabel.textContent = formatDuration(val);
  }
  renderResults();
});

els.allFiltersBtn.addEventListener("click", () => {
  state.filters = {
    maxStops: "any",
    airlines: new Set(),
    carryOnOnly: false,
    checkedBagOnly: false,
    refundableOnly: false,
    maxPrice: null,
    timeBucket: "any",
    maxDuration: null,
  };
  document.querySelector('input[name="stopsFilter"][value="any"]').checked = true;
  document.querySelector('input[name="timesFilter"][value="any"]').checked = true;
  els.filterCarryOn.checked = false;
  els.filterCheckedBag.checked = false;
  els.filterRefundable.checked = false;
  els.maxPriceRange.value = els.maxPriceRange.max;
  els.maxPriceLabel.textContent = "All prices";
  els.maxDurationRange.value = els.maxDurationRange.max;
  els.maxDurationLabel.textContent = "Any";
  els.airlinesFilterList.querySelectorAll(".airline-check").forEach((c) => {
    c.checked = false;
  });
  renderResults();
});

// Best / Cheapest tabs & Sort
els.tabBest.addEventListener("click", () => {
  state.activeTab = "best";
  renderResults();
});

els.tabCheapest.addEventListener("click", () => {
  state.activeTab = "cheapest";
  renderResults();
});

els.sortBtn.addEventListener("click", (e) => {
  e.stopPropagation();
  const willOpen = els.sortMenu.classList.contains("hidden");
  closeAllPopovers(els.sortMenu);
  els.sortMenu.classList.toggle("hidden", !willOpen);
});

els.sortMenu.addEventListener("click", (e) => {
  const btn = e.target.closest("[data-sort]");
  if (!btn) return;
  state.sortBy = btn.dataset.sort;
  els.sortLabel.textContent = btn.dataset.label;
  els.sortMenu.querySelectorAll(".menu-item").forEach((m) => m.classList.toggle("active", m === btn));
  els.sortMenu.classList.add("hidden");
  renderResults();
});

// Expand row + Verify + Booking links
els.flightsList.addEventListener("click", (e) => {
  const verifyBtn = e.target.closest(".verify-offer-btn");
  if (verifyBtn) {
    e.stopPropagation();
    handleVerifyOffer(verifyBtn.dataset.offerId);
    return;
  }

  const linksBtn = e.target.closest("button.airline-link-btn");
  if (linksBtn && !linksBtn.disabled) {
    e.stopPropagation();
    handleBookingLinks(linksBtn.dataset.journeyKey);
    return;
  }

  const summary = e.target.closest(".flight-summary");
  if (!summary) return;
  const row = summary.closest(".flight-row");
  const key = row?.dataset.journeyKey;
  if (!key) return;
  if (state.expandedKeys.has(key)) {
    state.expandedKeys.delete(key);
  } else {
    state.expandedKeys.add(key);
    if (!state.linksByKey[key]) {
      fetchBookingLinks(key);
    }
  }
  renderResults();
});

// Initialize
syncSearchUI();
