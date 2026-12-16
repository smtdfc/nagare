"use client";

import { cn } from "cn";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import Logo from "./logo";
import { useEffect, useState } from "react";
import { getCurrentGateway } from "@/lib/gateway";

export type LoginData = {
  gatewayURL: string;
  token: string;
};

type LoginFormProps = {
  onSubmit: (token: LoginData) => void;
};

export function LoginForm({ onSubmit }: LoginFormProps) {
  const [gateway, setGateway] = useState("");
  const [token, setToken] = useState("");
  const [showGatewayInput, setShowGatewayInput] = useState(false);

  useEffect(() => {
    const fetchData = async () => {
      const currentGateway = await getCurrentGateway();
      setGateway(currentGateway);
    };

    fetchData();
  }, []);

  const handleSubmit = (e: React.SyntheticEvent) => {
    e.preventDefault();
    onSubmit({ gatewayURL: gateway, token });
  };

  return (
    <div className={cn("flex flex-col gap-6")}>
      <form onSubmit={handleSubmit}>
        <FieldGroup>
          <div className="flex flex-col items-center gap-2 text-center">
            <a
              href="#"
              className="flex flex-col items-center gap-2 font-medium"
            >
              <Logo />
            </a>
            <h1 className="text-xl font-bold">Welcome to Nagare.</h1>
          </div>

          {showGatewayInput ? (
            <Field>
              <FieldLabel htmlFor="gateway">Gateway URL</FieldLabel>
              <Input
                id="gateway"
                type="text"
                defaultValue={gateway}
                onChange={(e) => setGateway(e.target.value)}
                required={showGatewayInput}
              />
            </Field>
          ) : (
            ""
          )}

          <Field>
            <div className="flex items-center">
              <FieldLabel htmlFor="token">Token</FieldLabel>
              <a
                href="#"
                onClick={() => setShowGatewayInput(!showGatewayInput)}
                className="ml-auto text-sm underline-offset-2 hover:underline"
              >
                {showGatewayInput ? "Less" : "More"}
              </a>
            </div>
            <Input
              id="token"
              type="password"
              placeholder="Your token"
              defaultValue={token}
              onChange={(e) => setToken(e.target.value)}
              required
            />
          </Field>
          <Field>
            <Button type="submit">Continue</Button>
          </Field>
        </FieldGroup>
      </form>
    </div>
  );
}
