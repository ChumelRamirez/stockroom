import { MoneyPipe } from './money.pipe';

describe('MoneyPipe', () => {
  const pipe = new MoneyPipe();

  it('formats cents as dollars', () => {
    expect(pipe.transform(123456)).toBe('$1,234.56');
  });

  it('treats missing values as zero', () => {
    expect(pipe.transform(undefined)).toBe('$0.00');
  });
});
