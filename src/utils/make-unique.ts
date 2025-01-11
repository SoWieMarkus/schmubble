export const makeUnique = <T>(array: T[]): T[] => {
    return [...new Set(array)];
}