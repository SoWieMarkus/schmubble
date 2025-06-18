import {
	DoubleCharacterEffect,
	DoubleWordEffect,
	StartEffect,
	TripleCharacterEffect,
	TripleWordEffect,
} from "./effect";

describe("Effect", () => {
	it("tripple word effect should have correct values", () => {
		const effect = TripleWordEffect;
		expect(effect.characterMultiplier).toBe(1);
		expect(effect.wordMultiplier).toBe(3);
		expect(effect.type).toBe("triple-word");
	});

	it("double word effect should have correct values", () => {
		const effect = DoubleWordEffect;
		expect(effect.characterMultiplier).toBe(1);
		expect(effect.wordMultiplier).toBe(2);
		expect(effect.type).toBe("double-word");
	});

	it("triple character effect should have correct values", () => {
		const effect = TripleCharacterEffect;
		expect(effect.characterMultiplier).toBe(3);
		expect(effect.wordMultiplier).toBe(1);
		expect(effect.type).toBe("triple-character");
	});

	it("double character effect should have correct values", () => {
		const effect = DoubleCharacterEffect;
		expect(effect.characterMultiplier).toBe(2);
		expect(effect.wordMultiplier).toBe(1);
		expect(effect.type).toBe("double-character");
	});

	it("start effect should have correct values", () => {
		const effect = StartEffect;
		expect(effect.characterMultiplier).toBe(1);
		expect(effect.wordMultiplier).toBe(2);
		expect(effect.type).toBe("start");
	});
});
