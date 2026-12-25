export const REPOSITORY_URL = 'https://github.com/Starosdev/scrutiny';

/** GitHub release page for a released version, or null for anything else (such as a development build). */
export function getReleaseUrl(version: string): string | null {
    return /^\d+\.\d+\.\d+(?:-beta\.\d+)?$/.test(version) ? `${REPOSITORY_URL}/releases/tag/v${version}` : null;
}

/** Release page for a version, or the repository when the version has no release. */
export function getVersionUrl(version: string): string {
    return getReleaseUrl(version) ?? REPOSITORY_URL;
}
