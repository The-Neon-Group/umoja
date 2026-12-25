import { useEffect, useState } from "react";
import { useRouter } from "expo-router";
import {
    Pressable,
    Text,
    TextInput,
    View,
} from "react-native";
import * as Automerge from "@automerge/automerge";
import { useAuth } from "../src/auth";
import {
    ensureLocalResident,
    ResidentFields,
    syncResident,
    updateLocalResident,
} from "../src/sync";

export default function HomeScreen() {
    const router = useRouter();
    const { tokens, ready, logout } = useAuth();

    const [fields, setFields] = useState<ResidentFields | null>(null);
    const [status, setStatus] = useState<string>("");
    const [busy, setBusy] = useState(false);

    const residentId = tokens?.resident_id;

    useEffect(() => {
        if (!residentId) {
            return;
        }
        ensureLocalResident(residentId).then((doc) => {
            setFields(Automerge.toJS(doc) as ResidentFields);
        });
    }, [residentId]);

    async function saveLocal() {
        if (!residentId || !fields) {
            return;
        }
        setBusy(true);
        setStatus("");
        try {
            const next = await updateLocalResident(residentId, fields);
            setFields(Automerge.toJS(next) as ResidentFields);
            setStatus("Saved locally");
        } catch (err) {
            setStatus(err instanceof Error ? err.message : "Save failed");
        } finally {
            setBusy(false);
        }
    }

    async function syncNow() {
        if (!residentId) {
            return;
        }
        setBusy(true);
        setStatus("");
        try {
            await syncResident(residentId);
            setStatus("Synced with central store");
        } catch (err) {
            setStatus(
                err instanceof Error
                  ? `Offline or rejected: ${err.message}`
                  : "Sync failed",
            );
        } finally {
            setBusy(false);
        }
    }

    if (!ready || !tokens) {
        return <Text style={{ padding: 24 }}>Loading...</Text>;
    }

    if (!fields) {
        return <Text style={{ padding: 24 }}>Loading local record...</Text>;
    }

    return (
        <View style={{ flex: 1, padding: 24, gap: 12 }}>
            <Text style={{ fontSize: 24 }}>Resident {residentId}</Text>

            <TextInput
              placeholder="Name"
              value={fields.name}
              onChangeText={(name: string) =>
                setFields({...fields, name})
              }
              style={{ borderWidth: 1, padding: 12 }}
            />

            <TextInput
              placeholder="Address"
              value={fields.address}
              onChangeText={(address: string) =>
                setFields({ ...fields, address })
              }
              style={{ borderWidth: 1, padding: 12 }}
            />

            <Pressable
              onPress={() =>
                setFields({
                    ...fields,
                    registeredVoter: !fields.registerdVoter,
                })
              }
              style={{ padding: 12, borderWidth: 1 }}
            >
                <Text>
                    Registered voter:{" "}
                    {fields.registeredVoter ? "Yes" : "No"}
                </Text>
            </Pressable>

            <Pressable
              onPress={saveLocal}
              disabled={busy}
              style={{ backgroundColor: "#1f6feb", padding: 14 }}
            >
                <Text style={{ color: "white", textAlign: "center" }}>
                    Save locally
                </Text>
            </Pressable>

            <Pressable
              onPress={syncNow}
              disabled={busy}
              style={{ backgroundColor: "#238636", padding: 14 }}
            >
                <Text style={{ color: "white", textAlign: "center" }}>
                    Sync with Umoja
                </Text>
            </Pressable>

            {status !== "" && <Text>{status}</Text>}

            <Pressable onPress={logout} style={{ marginTop: 24 }}>
                <Text>Sign out</Text>
            </Pressable>
        </View>
    );
}