import { describe, expect, it } from 'vitest';
import { languageText, ListTextError, plainText, selfPRText, skillLevelText, skillLineText, skillSetText, type ListText } from './listText';

describe('list text', () => {
  it('drops blank lines and outer spaces from a plain list', () => {
    // Given a list typed with a blank line and stray spaces
    const typed = '  Built the charger reports page \n\n Wrote release reports\n';

    // When it is read
    const items = plainText.fromText(typed);

    // Then only the trimmed lines remain
    expect(items).toEqual(['Built the charger reports page', 'Wrote release reports']);
  });

  it('reads a skill set line into its labels and tools', () => {
    // Given one set on a line
    const typed = 'Languages | 言語 | python, go ,java';

    // When it is read
    const sets = skillSetText.fromText(typed);

    // Then it has both labels and each tool
    expect(sets).toEqual([{ label_en: 'Languages', label_ja: '言語', tools: ['python', 'go', 'java'] }]);
  });

  it('names the line that lacks a part', () => {
    // Given a second line without its tools
    const typed = 'Languages | 言語 | python\nTesting | テスト';

    // When it is read
    const read = () => skillSetText.fromText(typed);

    // Then the error names line 2 and the parts it needs
    expect(read).toThrow(new ListTextError('Line 2 needs 3 parts: English label | Japanese label | tool, tool'));
  });

  it('refuses a language score outside 1 to 5', () => {
    // Given a score of 6
    const typed = 'en | Hello | English | 英語 | Fluent | 上級 | 6';

    // When it is read
    const read = () => languageText.fromText(typed);

    // Then the error names the line and the range
    expect(read).toThrow(new ListTextError('Line 1 needs a score from 1 to 5.'));
  });

  it('keeps the tools of one group together', () => {
    // Given two tools of one group and one of another
    const typed = '言語 | python | 設計\n言語 | go | 実装\nDB | postgres | 設計';

    // When it is read
    const groups = skillLevelText.fromText(typed);

    // Then there are two groups, in order
    expect(groups.map(g => [g.group, g.rows.map(r => r.tool)])).toEqual([
      ['言語', ['python', 'go']],
      ['DB', ['postgres']],
    ]);
  });
});

/** A repeatable random source (mulberry32), so a failing case fails again. */
function randomSource(seed: number): () => number {
  let state = seed;
  return () => {
    state = (state + 0x6d2b79f5) | 0;
    let mixed = Math.imul(state ^ (state >>> 15), 1 | state);
    mixed = (mixed + Math.imul(mixed ^ (mixed >>> 7), 61 | mixed)) ^ mixed;
    return ((mixed ^ (mixed >>> 14)) >>> 0) / 4294967296;
  };
}

const WORDS = ['python', '言語', 'C++', 'a: b', '(Go)', 'サーバー', '30%', 'é'];
const CASES = 200;

describe('any list survives being shown as text and read back', () => {
  const random = randomSource(20261221);
  const below = (limit: number) => Math.floor(random() * limit);
  const word = () => WORDS[below(WORDS.length)];
  const words = () => Array.from({ length: 1 + below(3) }, word).join(' ');
  const many = <T>(make: () => T) => Array.from({ length: below(5) }, make);

  const check = <T>(name: string, text: ListText<T>, make: () => T[]) =>
    it(name, () => {
      for (let i = 0; i < CASES; i++) {
        // Given a random list
        const items = make();

        // When it is shown as text and read back
        const read = text.fromText(text.toText(items));

        // Then nothing changed
        expect(read).toEqual(items);
      }
    });

  check('plain lines', plainText, () => many(words));
  check('skill sets', skillSetText, () => many(() => ({ label_en: words(), label_ja: words(), tools: many(word) })));
  check('skill lines', skillLineText, () => many(() => ({ label: words(), tools: many(word), text: random() < 0.5 ? '' : words() })));
  check('self-PR', selfPRText, () => many(() => ({ heading: words(), text: words() })));
  check('languages', languageText, () =>
    many(() => ({
      code: word(),
      hello: words(),
      name_en: words(),
      name_ja: words(),
      level_en: words(),
      level_ja: words(),
      score: 1 + below(5),
    })),
  );
  check('skill levels', skillLevelText, () =>
    many(words)
      .filter((group, i, all) => all.indexOf(group) === i)
      .map(group => ({ group, rows: [{ tool: word(), level: words() }, ...many(() => ({ tool: word(), level: words() }))] })),
  );
});
