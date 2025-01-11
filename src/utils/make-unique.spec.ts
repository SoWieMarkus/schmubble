import { makeUnique } from './make-unique';

describe('makeUnique', () => {
    it('should return an array with unique values', () => {
        const input = [1, 2, 2, 3, 4, 4, 5];
        const output = [1, 2, 3, 4, 5];
        expect(makeUnique(input)).toEqual(output);
    });

    it('should return an empty array when input is empty', () => {
        const input: number[] = [];
        const output: number[] = [];
        expect(makeUnique(input)).toEqual(output);
    });

    it('should return the same array if all elements are unique', () => {
        const input = [1, 2, 3, 4, 5];
        const output = [1, 2, 3, 4, 5];
        expect(makeUnique(input)).toEqual(output);
    });

    it('should handle arrays with different types of elements', () => {
        const input = [1, '1', 2, '2', 3, '3'];
        const output = [1, '1', 2, '2', 3, '3'];
        expect(makeUnique(input)).toEqual(output);
    });

    it('should handle arrays with objects', () => {
        const obj1 = { a: 1 };
        const obj2 = { b: 2 };
        const input = [obj1, obj1, obj2, obj2];
        const output = [obj1, obj2];
        expect(makeUnique(input)).toEqual(output);
    });
});