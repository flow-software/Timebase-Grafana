import { buildTree } from './tree';
import { ObjectOption } from './types';
import {
  findFolder,
  folderPaths,
  folderVariable,
  listOf,
  sortVariables,
  toPattern,
  variableOptions,
  wholeVariableName,
} from './variables';

describe('wholeVariableName', () => {
  it('reads $name and ${name}', () => {
    expect(wholeVariableName('$tag')).toBe('tag');
    expect(wholeVariableName('${tag}')).toBe('tag');
  });

  it('ignores ids that only contain a variable', () => {
    expect(wholeVariableName('default:Boilers.$site.Pressure')).toBeUndefined();
    expect(wholeVariableName('${tag:csv}')).toBeUndefined();
    expect(wholeVariableName('default:Boilers.Pressure')).toBeUndefined();
  });
});

describe('listOf', () => {
  it('lists up to three values, then counts the rest', () => {
    expect(listOf([])).toBe('no value');
    expect(listOf(['a', 'b'])).toBe('a, b');
    expect(listOf(['a', 'b', 'c', 'd', 'e'])).toBe('a, b, c and 2 more');
  });
});

const objects: ObjectOption[] = [
  { elementId: 'CNC', displayName: 'CNC', type: 'Dataset', isFolder: true },
  ...['CNC01', 'CNC02'].flatMap((m) =>
    ['FeedRate', 'State'].map((t) => ({
      elementId: `CNC:${m}.${t}`,
      displayName: `${m}.${t}`,
      type: 'Tag',
      parentId: 'CNC',
      isFolder: false,
    }))
  ),
  {
    elementId: 'CNC:CNC01.Spindle.Speed',
    displayName: 'CNC01.Spindle.Speed',
    type: 'Tag',
    parentId: 'CNC',
    isFolder: false,
  },
];
const tree = buildTree(objects);
const tagIds = new Set(objects.filter((o) => !o.isFolder).map((o) => o.elementId));

describe('folder prefixes', () => {
  it('gives datasets and path folders the start of their ElementIds', () => {
    expect(tree[0].prefix).toBe('CNC');
    expect(findFolder(tree, 'CNC01')?.prefix).toBe('CNC:CNC01');
    expect(findFolder(tree, 'CNC:CNC02')?.prefix).toBe('CNC:CNC02');
    expect(findFolder(tree, 'Spindle')?.prefix).toBe('CNC:CNC01.Spindle');
    expect(findFolder(tree, 'NC01')).toBeUndefined();
  });
});

describe('toPattern', () => {
  it('puts the variable where the folder name was', () => {
    expect(toPattern('CNC:CNC01.FeedRate', 'CNC:CNC01', 'CNC01', 'machine')).toBe('CNC:$machine.FeedRate');
    expect(toPattern('CNC:CNC01.FeedRate', 'CNC:CNC01', 'CNC:CNC01', 'machine')).toBe('$machine.FeedRate');
    expect(toPattern('CNC:CNC01x', 'CNC:CNC01', 'CNC01', 'm')).toBe('CNC:${m}x');
  });
});

describe('folderVariable', () => {
  it('copies the first matching folder with patterns for its tags', () => {
    const f = folderVariable({ name: 'machine', values: ['nope', 'CNC01', 'CNC02'] }, tree)!;
    expect(f.example.label).toBe('CNC01');
    expect(f.tree.label).toBe('$machine');
    expect(f.tree.tagIds).toEqual(['CNC:$machine.Spindle.Speed', 'CNC:$machine.FeedRate', 'CNC:$machine.State']);
    expect(f.examples.get('CNC:$machine.FeedRate')).toBe('CNC:CNC01.FeedRate');
  });
});

describe('sortVariables', () => {
  it('splits tag variables from folder variables and drops the rest', () => {
    const { tags, folders } = sortVariables(
      [
        { name: 'machine', values: ['CNC02'] },
        { name: 'feed', values: ['CNC:CNC01.FeedRate'] },
        { name: 'interval', values: ['5m'] },
        { name: 'kept', values: ['x'] },
      ],
      tree,
      tagIds,
      ['$kept']
    );
    expect(tags.map((v) => v.name)).toEqual(['feed', 'kept']);
    expect(folders.map((v) => v.name)).toEqual(['machine']);
  });
});

describe('variableOptions', () => {
  it('lists the folders under a parent by name', () => {
    expect(variableOptions('folders', tree, objects, ['CNC'], []).value).toEqual(['CNC01', 'CNC02']);
    expect(variableOptions('folders', tree, objects, ['CNC01'], []).value).toEqual(['Spindle']);
  });

  it('lists picked tags by name with their ElementIds as values', () => {
    expect(variableOptions('tags', tree, objects, [], ['CNC:CNC02.State', 'CNC:CNC02.State'])).toEqual({
      text: ['CNC02.State'],
      value: ['CNC:CNC02.State'],
    });
  });

  it('offers parents with folders under them for the editor', () => {
    expect(folderPaths(tree).map((f) => [f.path, f.prefix, f.count])).toEqual([
      ['CNC', 'CNC', 2],
      ['CNC / CNC01', 'CNC:CNC01', 1],
    ]);
  });
});
