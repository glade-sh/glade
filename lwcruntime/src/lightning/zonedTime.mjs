// The text of dates and times in an input, and their value in ISO form. A
// datetime is shown and typed in the user's time zone and sent in UTC. A time
// has no zone.
import locale from "@salesforce/i18n/locale";
import timeZone from "@salesforce/i18n/timeZone";

const clean = text => String(text ?? "").replace(/\u202f/g, " ").trim();
const pad = (number, length = 2) => String(number).padStart(length, "0");

function dateFormatter() {
  return new Intl.DateTimeFormat(locale, { timeZone: "UTC", year: "numeric", month: "short", day: "numeric" });
}

export function dateToText(day) {
  const date = new Date(day + "T00:00:00Z");
  return Number.isNaN(date.getTime()) ? String(day ?? "") : dateFormatter().format(date);
}

// textToDate reads the displayed format of the locale or an ISO day. It gives
// null for other text and for a day that no calendar has.
export function textToDate(input) {
  const text = clean(input);
  if (/^\d{4}-\d{2}-\d{2}$/.test(text)) {
    const date = new Date(text + "T00:00:00Z");
    return Number.isNaN(date.getTime()) || date.toISOString().slice(0, 10) !== text ? null : text;
  }
  const formatter = dateFormatter();
  const parts = formatter.formatToParts(new Date("2024-12-31T00:00:00Z"));
  const escape = value => value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const pattern = parts.map(part => ["day", "year"].includes(part.type) ? "(\\d+)" :
    part.type === "month" ? "(.+?)" : escape(part.value)).join("");
  const match = new RegExp("^" + pattern + "$", "i").exec(text);
  if (!match) return null;
  const values = {};
  let index = 1;
  for (const part of parts) if (["day", "month", "year"].includes(part.type)) values[part.type] = match[index++];
  const month = Array.from({ length: 12 }, (_, index) => formatter.formatToParts(new Date(Date.UTC(2024, index, 1)))
    .find(part => part.type === "month").value.toLowerCase()).indexOf(values.month.toLowerCase());
  const date = new Date(Date.UTC(Number(values.year), month, Number(values.day)));
  if (month < 0 || values.year.length !== 4 || date.getUTCDate() !== Number(values.day)) return null;
  return date.toISOString().slice(0, 10);
}

export function timeToText(time) {
  const match = /^(\d{2}):(\d{2})/.exec(String(time ?? ""));
  if (!match) return String(time ?? "");
  const date = new Date(Date.UTC(1970, 0, 1, Number(match[1]), Number(match[2])));
  return clean(new Intl.DateTimeFormat(locale, { timeZone: "UTC", hour: "numeric", minute: "2-digit" }).format(date));
}

// textToTime reads "9:30 AM", "21:30" and the ISO form, and gives HH:mm:ss.SSS.
export function textToTime(input) {
  const match = /^(\d{1,2}):(\d{2})(?::(\d{2})(?:\.(\d{1,3}))?)?\s*([ap])?\.?(?:m\.?)?z?$/i.exec(clean(input));
  if (!match) return null;
  let hour = Number(match[1]);
  const half = match[5]?.toLowerCase();
  if (half) {
    if (hour < 1 || hour > 12) return null;
    hour = hour % 12 + (half === "p" ? 12 : 0);
  }
  if (hour > 23 || Number(match[2]) > 59 || Number(match[3] || 0) > 59) return null;
  return `${pad(hour)}:${match[2]}:${match[3] || "00"}.${(match[4] || "").padEnd(3, "0")}`;
}

function zoneParts(instant) {
  const parts = {};
  for (const { type, value } of new Intl.DateTimeFormat("en-US", { timeZone, hourCycle: "h23", year: "numeric",
    month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", second: "2-digit" }).formatToParts(instant)) parts[type] = value;
  return parts;
}

// instantToLocal gives the day and the time of an instant in the user's zone,
// and null for text without a zone, which an older version could store.
export function instantToLocal(value) {
  const instant = new Date(String(value ?? ""));
  if (!/T.*(?:Z|[+-]\d{2}:?\d{2})$/.test(String(value ?? "")) || Number.isNaN(instant.getTime())) return null;
  const parts = zoneParts(instant);
  return { date: `${pad(parts.year, 4)}-${parts.month}-${parts.day}`, time: `${parts.hour}:${parts.minute}:${parts.second}.000` };
}

// localToInstant gives the instant of a day and a time in the user's zone. An
// hour that the change of the clocks skips moves forward.
export function localToInstant(date, time) {
  const wanted = Date.parse(`${date}T${time}Z`);
  // The first guess can use the offset of the other side of a clock change.
  const correct = guess => {
    const parts = zoneParts(new Date(guess));
    const shown = Date.UTC(Number(parts.year), Number(parts.month) - 1, Number(parts.day), Number(parts.hour), Number(parts.minute), Number(parts.second));
    return guess + Math.floor(wanted / 1000) * 1000 - shown;
  };
  const first = correct(wanted), second = correct(first);
  return new Date(correct(second) === second ? second : Math.max(first, second)).toISOString();
}
