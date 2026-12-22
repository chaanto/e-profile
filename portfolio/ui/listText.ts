/** Converts one kind of list to the text a person edits, one item per line, and back. */
export interface ListText<Item> {
  /** What one line looks like, shown under the field. */
  hint: string;
  toText: (items: Item[]) => string;
  /** Throws a ListTextError for a line it can't read, so nothing typed is dropped silently. */
  fromText: (text: string) => Item[];
}

/** A line that can't be read, worded for the person who typed it. */
export class ListTextError extends Error {}

export interface SkillSet {
  label_en: string;
  label_ja: string;
  tools: string[];
}

export interface Language {
  code: string;
  hello: string;
  name_en: string;
  name_ja: string;
  level_en: string;
  level_ja: string;
  score: number;
}

export interface SkillLine {
  label: string;
  tools: string[];
  text: string;
}

export interface SkillLevelGroup {
  group: string;
  rows: { tool: string; level: string }[];
}

export interface SelfPR {
  heading: string;
  text: string;
}

const TOP_SCORE = 5; // The page draws a five-step meter

const splitTools = (cell: string) =>
  cell
    .split(',')
    .map(tool => tool.trim())
    .filter(Boolean);
const joinTools = (tools: string[]) => tools.join(', ');

/** A list whose items are plain texts. */
export const plainText: ListText<string> = {
  hint: 'One per line.',
  toText: items => items.join('\n'),
  fromText: text =>
    text
      .split('\n')
      .map(line => line.trim())
      .filter(Boolean),
};

/** A list whose items have parts, written on a line between | signs. */
function partsText<Item>(
  parts: string[],
  toCells: (item: Item) => string[],
  fromCells: (cells: string[], line: number) => Item,
): ListText<Item> {
  const shape = parts.join(' | ');
  return {
    hint: `One per line: ${shape}`,
    toText: items => items.map(item => toCells(item).join(' | ')).join('\n'),
    fromText: text =>
      text.split('\n').flatMap((typed, index) => {
        if (!typed.trim()) return [];
        const cells = typed.split('|').map(cell => cell.trim());
        if (cells.length !== parts.length) throw new ListTextError(`Line ${index + 1} needs ${parts.length} parts: ${shape}`);
        return [fromCells(cells, index + 1)];
      }),
  };
}

export const skillSetText = partsText<SkillSet>(
  ['English label', 'Japanese label', 'tool, tool'],
  set => [set.label_en, set.label_ja, joinTools(set.tools)],
  ([label_en, label_ja, tools]) => ({ label_en, label_ja, tools: splitTools(tools) }),
);

export const skillLineText = partsText<SkillLine>(
  ['label', 'tool, tool', 'text instead of tools'],
  line => [line.label, joinTools(line.tools), line.text],
  ([label, tools, text]) => ({ label, tools: splitTools(tools), text }),
);

export const selfPRText = partsText<SelfPR>(
  ['heading', 'text'],
  part => [part.heading, part.text],
  ([heading, text]) => ({ heading, text }),
);

export const languageText = partsText<Language>(
  ['code', 'greeting', 'English name', 'Japanese name', 'English level', 'Japanese level', 'score 1 to 5'],
  l => [l.code, l.hello, l.name_en, l.name_ja, l.level_en, l.level_ja, String(l.score)],
  ([code, hello, name_en, name_ja, level_en, level_ja, typedScore], line) => {
    const score = Number(typedScore);
    if (!Number.isInteger(score) || score < 1 || score > TOP_SCORE) {
      throw new ListTextError(`Line ${line} needs a score from 1 to ${TOP_SCORE}.`);
    }
    return { code, hello, name_en, name_ja, level_en, level_ja, score };
  },
);

const skillLevelRows = partsText<{ group: string; tool: string; level: string }>(
  ['group', 'tool', 'level'],
  row => [row.group, row.tool, row.level],
  ([group, tool, level]) => ({ group, tool, level }),
);

/** One tool per line. Lines that follow each other with the same group form that group. */
export const skillLevelText: ListText<SkillLevelGroup> = {
  hint: skillLevelRows.hint,
  toText: groups => skillLevelRows.toText(groups.flatMap(({ group, rows }) => rows.map(row => ({ group, ...row })))),
  fromText: text => {
    const groups: SkillLevelGroup[] = [];
    for (const { group, ...row } of skillLevelRows.fromText(text)) {
      const last = groups.at(-1);
      if (last?.group === group) last.rows.push(row);
      else groups.push({ group, rows: [row] });
    }
    return groups;
  },
};
