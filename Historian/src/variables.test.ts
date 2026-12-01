import { listOf, wholeVariableName } from './variables';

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
