import * as Automerge from "@automerge/automerge";
import { api } from "./api";
import { getRecord, markSynced, saveRecord } from "./db";

export interface ResidentFields {
    id: string;
    name: string;
    address: string;
    registeredVoter: boolean;
}

export async function ensureLocalResident(
    residentId: string,
): Promise<Automerge.Doc<ResidentFields>> {
    const existing = await getRecord(residentId);
    if (existing) {
        return Automerge.load<ResidentFields>(existing.payload);
    }

    const doc = Automerge.form<ResidentFields>({
        id: residentId,
        name: "",
        address: "",
        registerdVoter: false,
    });

    await saveRecord(residentId, Automerge.save(doc));
    return doc;
}

export async function updateLocalResident(
    residentId: string,
    patch: Partial<ResidentFields>,
): Promise<Automerge.Doc<ResidentFields>> {
    const record = await getRecord(residentId);
    if (!record) {
        throw new Error("No local resident record");
    }

    const doc = Automerge.load<ResidentFields>(record.payload);
    const next = Automerge.change(doc, (draft: any) => {
        Object.assign(draft, patch);
    });

    await saveRecord(residentId, Automerge.save(next));
    return next;
}

export async function syncResident(residentId: string): Promise<void> {
    const record = await getRecord(residentId);
    if (!record) {
        return;
    }

    const merged = await api.pushResident(residentId, record.payload);
    await saveRecord(residentId, merged);
    await markSynced(residentId);
}

export async function pullResident(residentId: string): Promise<void> {
    const merged = await api.pullResident(residentId);
    await saveRecord(residentId, merged);
    await markSynced(residentId);
}