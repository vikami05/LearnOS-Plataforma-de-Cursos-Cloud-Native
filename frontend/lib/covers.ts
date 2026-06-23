const covers = ['/course-cover-1.svg', '/course-cover-2.svg', '/course-cover-3.svg', '/course-cover-4.svg'];

export function coverForIndex(index: number) {
  return covers[index % covers.length];
}

export function coverForTitle(title: string): string | null {
  const lower = title.toLowerCase();
  if (lower.includes('python')) return '/course-python.jpg';
  if (lower.includes('go') && !lower.includes('python')) return '/course-go.jpg';
  return null;
}
