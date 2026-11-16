{
  description = "学習ツリーの開発環境";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      forAllSystems = nixpkgs.lib.genAttrs [ "aarch64-darwin" ];
      pkgsFor =
        system:
        import nixpkgs {
          inherit system;
          config = {
            allowUnfree = true;
            android_sdk.accept_license = true;
          };
        };
    in
    {
      devShells = forAllSystems (
        system:
        let
          pkgs = pkgsFor system;
          android = pkgs.androidenv.composeAndroidPackages {
            platformVersions = [ "36" ];
            buildToolsVersions = [ "36.0.0" ];
            includeNDK = true;
            ndkVersions = [ "26.3.11579264" ];
            includeEmulator = false;
          };
          androidSdk = "${android.androidsdk}/libexec/android-sdk";
        in
        {
          default = pkgs.mkShellNoCC {
            packages = [
              pkgs.go_1_27
              pkgs.nodejs_26
              pkgs.pnpm_12
              pkgs.go-task
              pkgs.golangci-lint
              pkgs.lefthook
              pkgs.jdk21
              android.androidsdk
              pkgs.firebase-tools
              pkgs.google-cloud-sdk
              pkgs.nixfmt
            ];
            ANDROID_HOME = androidSdk;
            ANDROID_NDK_HOME = "${androidSdk}/ndk/26.3.11579264";
            JAVA_HOME = pkgs.jdk21.home;
            GOTOOLCHAIN = "local";
          };
        }
      );

      formatter = forAllSystems (system: (pkgsFor system).nixfmt-tree);
    };
}
