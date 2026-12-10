import { Link } from "react-router-dom";
import { AuthLayout } from "@/components/layout/AuthLayout";
import { Button } from "@/components/ui/button";
import { usePhrase } from "@/features/i18n/i18n";
import { welcomeLinks } from "@/features/welcome/config";

const GITHUB = welcomeLinks.github;

/** Shown from the sign-in page when the visitor is not this installation's owner. */
export function ForVisitors() {
  const phrase = usePhrase();
  return (
    <AuthLayout>
      <h1 className="text-3xl font-bold tracking-tight">
        {phrase("This site is privately hosted")}
      </h1>
      <p className="mt-2 text-sm text-muted-foreground">
        {phrase(
          "This installation of Njiwa Mail is self-hosted for its owner. Sign-in is only for that owner.",
        )}
      </p>
      <div className="mt-6 space-y-3 text-sm">
        <p>
          {phrase(
            "To run Njiwa Mail yourself, get it from GitHub and install it on your own server.",
          )}
        </p>
        <ol className="list-decimal space-y-2 pl-5 text-muted-foreground">
          <li>{phrase("Open the project on GitHub.")}</li>
          <li>
            {phrase(
              "Follow the install guide in the repository. A new installation asks you to create the first account on your server.",
            )}
          </li>
        </ol>
      </div>
      <div className="mt-8 flex flex-col gap-3">
        <Button asChild className="w-full">
          <a href={GITHUB} target="_blank" rel="noreferrer">
            {phrase("Open GitHub")}
          </a>
        </Button>
        <Button asChild variant="outline" className="w-full">
          <Link to="/contact">{phrase("Contact the developer")}</Link>
        </Button>
      </div>
      <div className="mt-6 text-sm text-primary">
        <Link to="/login">{phrase("Back to sign in")}</Link>
      </div>
    </AuthLayout>
  );
}

export function Contact() {
  const phrase = usePhrase();
  return (
    <AuthLayout>
      <h1 className="text-3xl font-bold tracking-tight">{phrase("Contact the developer")}</h1>
      <p className="mt-2 text-sm text-muted-foreground">
        {phrase("Email the developer, or call the number below.")}
      </p>
      <dl className="mt-8 space-y-4 text-sm">
        <div>
          <dt className="font-medium">{phrase("Email")}</dt>
          <dd className="mt-1">
            <a className="text-primary underline" href="mailto:d.utenga@h4ckit.tech">
              d.utenga@h4ckit.tech
            </a>
          </dd>
        </div>
        <div>
          <dt className="font-medium">{phrase("Phone")}</dt>
          <dd className="mt-1">
            <a className="text-primary underline" href="tel:+255779581884">
              +255 779 581 884
            </a>
          </dd>
        </div>
      </dl>
      <div className="mt-8 flex gap-4 text-sm text-primary">
        <Link to="/login">{phrase("Back to sign in")}</Link>
        <Link to="/for-visitors">{phrase("Get Njiwa Mail")}</Link>
      </div>
    </AuthLayout>
  );
}
