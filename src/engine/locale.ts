import { z } from "zod";

export const Locale = {
    DE: "DE",
    EN: "EN",
}


export const LocaleSchema = z.union([z.literal(Locale.DE), z.literal(Locale.EN)]);

export type Locale = z.infer<typeof LocaleSchema>;