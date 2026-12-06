{
  description = "学習ツリーの開発環境";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      forAllSystems = nixpkgs.lib.genAttrs [
        "aarch64-darwin"
        "x86_64-linux"
      ];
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
          checkTools = [
            pkgs.go_1_27
            pkgs.nodejs_26
            pkgs.pnpm_12
            pkgs.go-task
            pkgs.golangci-lint
            pkgs.lefthook
            pkgs.python314
            pkgs.uv
            pkgs.nixfmt
          ];
          checkEnv = {
            GOTOOLCHAIN = "local";
            UV_PYTHON_DOWNLOADS = "never";
            UV_PYTHON_PREFERENCE = "only-system";
          };
        in
        {
          default = pkgs.mkShellNoCC (
            checkEnv
            // {
              packages = checkTools ++ [
                pkgs.jdk21
                android.androidsdk
                pkgs.firebase-tools
                pkgs.google-cloud-sdk
                pkgs.drawio
              ];
              ANDROID_HOME = androidSdk;
              ANDROID_NDK_HOME = "${androidSdk}/ndk/26.3.11579264";
              JAVA_HOME = pkgs.jdk21.home;
              DRAWIO_BIN = "${pkgs.drawio}/bin/drawio";
            }
          );
          # go test -race は Linux では cgo と C のコンパイラが要る（macOS では要らない）
          # mkShell にすると macOS で xcrun が入れ替わり git が動かなくなるので、Linux にだけ C のコンパイラを足す
          ci = pkgs.mkShellNoCC (
            checkEnv
            // {
              packages = checkTools ++ pkgs.lib.optional pkgs.stdenv.hostPlatform.isLinux pkgs.stdenv.cc;
            }
          );
        }
      );

      formatter = forAllSystems (system: (pkgsFor system).nixfmt-tree);
    };
}
