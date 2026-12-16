import { isISO8601 } from "class-validator";

export const toNumber = ({ value }: { value: unknown }) =>
  typeof value === "string" && /^-?\d+(?:\.\d+)?$/.test(value.trim())
    ? Number(value)
    : value;

export const toDate = ({ value }: { value: unknown }) =>
  typeof value === "string" && isISO8601(value, { strict: true })
    ? new Date(value)
    : value;
