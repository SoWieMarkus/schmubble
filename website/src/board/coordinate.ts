import z from "zod";

export const CoordinateSchema = z.object({
    row: z.number().int().min(0),
    column: z.number().int().min(0),
});

export type Coordinate = z.infer<typeof CoordinateSchema>;
