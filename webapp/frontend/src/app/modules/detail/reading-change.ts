import { SmartAttributeModel } from 'app/core/models/measurements/smart-attribute-model';
import { SmartModel } from 'app/core/models/measurements/smart-model';

export function readingChange(reports: SmartModel[], key: string, ata: boolean) {
    const [current, previous] = reports;
    const attr = current.attrs[key];
    const prior = previous?.attrs?.[key];
    const read = (a?: SmartAttributeModel) => (ata ? a?.raw_value : a?.value);
    const latest = read(attr);
    const comparable =
        prior &&
        previous.device_protocol === current.device_protocol &&
        previous.device_wwn === current.device_wwn &&
        prior.attribute_id === attr.attribute_id &&
        prior.name === attr.name &&
        Date.parse(previous.date) < Date.parse(current.date);
    const before = comparable ? read(prior) : null;
    const change = Number.isFinite(before) && Number.isFinite(latest) ? latest - before : null;
    return { attr, latest, before, change };
}
