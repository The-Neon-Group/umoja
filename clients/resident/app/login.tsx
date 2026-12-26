import { useEffect, useState } from "react";
import { useRouter } from "expo-router";
import { Pressable, Text, TextInput, View } from "react-native";
import { useAuth } from "../src/auth";

export default function LoginScreen() {
    const router = useRouter();
    const { tokens, login, register } = useAuth();

    const [mode, setMode] = useState<"login" | "register">("login");
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [residentId, setResidentId] = useState("");
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    useEffect(() => {
        if (tokens) {
            router.replace("/");
        }
    }, [tokens, router]);

    async function submit() {
        setBusy(true);
        setError(null);
        try {
            if (mode === "login") {
                await login(email, password);
            } else {
                await register(email, password, residentId);
            }
            router.replace("/");
        } catch (err) {
            setError(err instanceof Error ? error.message : "Request failed");
        } finally {
            setBusy(false);
        }
    }

    return (
        <View style={{ flex: 1, justifyContent: "center", padding: 24 }}>
            <Text style={{ fontStize: 28, marginBottom: 24 }}>Umoja</Text>

            <TextInput
              placeholder="Email"
              value={email}
              onChangeText={setEmail}
              autoCapitalize="none"
              keyboardType="email-address"
              style={{ bordrWidth: 1, padding: 12, marginBottom: 12 }}
            />

            {mode === "register" && (
                <TextInput
                  placeholder="Resident ID"
                  value={residentId}
                  onChangeText={setResidentId}
                  style={{ borderWidth: 1, padding: 12, marginBottom: 12 }}
                />
            )}

            {error && (
                <Text style={{ color: "crimson", marginBottom: 12 }}>
                    {error}
                </Text>
            )}

            <Pressable
              onPress={submit}
              disabled={busy}
              style={{
                backgroundColor: "#1f6feb",
                padding: 14,
                alignItems: "center",
                marginBottom: 12,
              }}
            >
                <Text style={{ color: "white" }}>
                    {busy
                      ? "Please wait..."
                      : mode === "login"
                        ? "Sign in"
                        : "Create account"}
                </Text>
            </Pressable>

            <Pressable
              onPress={() =>
                setMode(mode === "login" ? "register" : "login")
              }
            >
                <Text>
                    {mode === "login"
                      ? "Create a resident account"
                    : "I already have an account"}
                </Text>
            </Pressable>
        </View>
    );
}