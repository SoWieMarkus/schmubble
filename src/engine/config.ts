import { z } from "zod";

const LetterSchema = z.object({
    letter: z.string().min(1).max(1),
    value: z.number().int().min(1),
    amount: z.number().int().min(1)
})
const ConfigSchema = z.record(z.string(), LetterSchema);

export const readConfig = () => {

}