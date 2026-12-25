# Scrutiny Frontend

Scrutiny starts with a responsive drive register. Use **More → Switch to Classic** and **Use new UI** to switch layouts. The browser stores this display choice under the installation base path. Changing it reloads the current URL. Classic redirects the new combined storage route to its dashboard. It does not write shared server settings.

Angular 22 application for the Scrutiny Hard Drive Health Dashboard.

## Interface selection

The protected layout owns the register state. The dashboard, mobile home and mobile drives routes use `canMatch` to select the interface. Keep the auth guard above both variants. The browser key is `scrutiny:interface:` followed by the app base href. Only the value `classic` opts out. If storage is unavailable, the default still renders and the switch explains the limitation. No database migration is required.

The list requests `GET /api/summary?page=1&page_size=25&view=register&sort=status_desc&display=label`. Use `pagination.register.order` to read the summary map in server order. Counts are independent of search, host and health filters. Register requests never populate the Classic dashboard cache. A response without register metadata uses page-local search and status filtering. Cards retain host paging. The temperature chart loads history only for the selected drives.

Compare keeps selected readings in the protected layout's `RegisterState`. Only the comparison table subscribes to full replacement risk for the selected drives on the dashboard. The list and Cards show the level stored at the drive's last upload. Compare requests the current one. An unavailable assessment affects only its own column.

The age warning in Drives and Evidence follows the SMART reading date. The API also exposes an optional `stale` flag for missed-ping monitoring. Its configured timeout and cached last submission time can differ from the 14-day reading warning. Keep these checks separate when testing the [summary contract](../../docs/openapi.yaml).

The register uses bundled fonts and icons. Keep shared template overrides scoped to `body.register-ui` in `src/styles/_register.scss`. The legacy utility sheet uses important declarations. Check actual wrapping, layout and focus after changing shared templates. See [frontend verification](../../TESTING.md#7-frontend-verification).

Resize an open dashboard from 1440 to 1920 to 3440 px and back without reloading. The toolbar and drive list should stay aligned and use the available width. Check Cards and drive detail too. Keep line-length limits on explanatory text so tables and charts can expand.

## Development server

```bash
npm install --legacy-peer-deps
npm run start -- --serve-path="/web/" --port 4200
```

Navigate to `http://localhost:4200/web/`. The app will automatically reload on source file changes.

## Build

```bash
npm run build:prod -- --output-path=../../dist
```

## Running unit tests

```bash
npm test -- --watch=false                             # Run tests once
npm test -- --watch=false --browsers=ChromeHeadless   # Headless CI mode
npx ng test --watch=false --code-coverage             # Run with coverage
```

## Linting

```bash
npm run lint
```
