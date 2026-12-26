import { getReleaseUrl, getVersionUrl } from './release-url.utils';

describe('release URLs', () => {
    it('links stable and beta release versions to their GitHub release tags', () => {
        expect(getReleaseUrl('1.76.2')).toBe('https://github.com/Starosdev/scrutiny/releases/tag/v1.76.2');
        expect(getReleaseUrl('1.77.0-beta.1')).toBe('https://github.com/Starosdev/scrutiny/releases/tag/v1.77.0-beta.1');
        expect(getReleaseUrl('dev')).toBeNull();
        expect(getReleaseUrl('1.76.2-3-gabc')).toBeNull();
    });

    it('falls back to the repository for versions without a release', () => {
        expect(getVersionUrl('2.0.0')).toBe('https://github.com/Starosdev/scrutiny/releases/tag/v2.0.0');
        expect(getVersionUrl('dev-2.0.0')).toBe('https://github.com/Starosdev/scrutiny');
    });
});
