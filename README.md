# OCF Scheduler CF CLI Plugin

# What is OCFScheduler

**ocf-scheduler-cf-plugin** enables you to interact with the OCF Scheduler API for scheduling calls and jobs.

## How to install

You need the [cf CLI](https://docs.cloudfoundry.org/cf-cli/install-go-cli.html), version 7 or later.

1. Open the [latest release](https://github.com/cloudfoundry-community/ocf-scheduler-cf-plugin/releases/latest) and download the file for your machine:

   | Machine | File name ends in |
   |---|---|
   | Linux, Intel or AMD | `linux.amd64` |
   | Linux, ARM | `linux.arm64` |
   | Mac, Apple silicon | `darwin.arm64` |
   | Mac, Intel | `darwin.amd64` |
   | Windows | `windows.amd64.exe` |

2. Compute the SHA-256 checksum of the downloaded file. It must match the `sha256:` value that the release page shows beside that file:

   | System | Command |
   |---|---|
   | Linux | `sha256sum "<file>"` |
   | macOS | `shasum -a 256 "<file>"` |
   | Windows | `certutil -hashfile "<file>" SHA256` |

3. Install the plugin from the file:
   ```
   cf install-plugin -f "<file>"
   ```
   `-f` skips the confirmation and replaces an older version of the plugin.

4. Check that `cf plugins` lists `OCFScheduler` with the version that you downloaded.

To update the plugin, do the same with a newer release. To remove it, run `cf uninstall-plugin OCFScheduler`.

### Build from source

This needs Go and GNU Make:
```
git clone https://github.com/cloudfoundry-community/ocf-scheduler-cf-plugin
cd ocf-scheduler-cf-plugin
make install
```

## Certificates

The plugin verifies the certificate of the scheduler, which older versions did not. If a private CA signed that certificate, your machine has to trust that CA. The plugin skips the check only when you used `cf api` or `cf login` with `--skip-ssl-validation`, which is for testing only: someone on the network can then take your password and token.

The plugin does not follow a redirect from `https` to `http`, because your token would be sent without encryption.

## Exit codes

A command exits with 0 when it worked and with 1 when it failed, so a script can check it. Answering
no when a delete asks for confirmation is not a failure.

## Extended Build Metadata

The extended build metadata is available by executing the plugin itself.

```
./ocf-scheduler-cf-plugin
```

## Release Engineering Information

### GMake targets for pipelining

Generate release artifacts in the ***releases*** directory.  SHA-256 and SHA-1 checksum files
(`.sha256` and `.sha1`) are created for each artifact as well. The cf CLI still needs the SHA-1.
```
gmake ci-release VERSION=<major.minor,patch> [SEMVER_PRERELEASE=<prerelease-metadata>] [SEMVER_BUILDMETA=<buid-metadata>]
```

Cleans up after the artifacts are copied 
```
gmake release-clean

```
### GMake targets for manual release engineering

You can use the pipelining targets, but for manual release engineering testing the following
additional targets can be used for release build testing.

Same as ci-release but the version information is picked up from the latest tag.  The patch
version is incremented to avoid version confusion for actual releases and the prerelease is set to dev.  
The same GMake variables used on ci-release can be used on release-all
```
gmake release-all
```

## GMake targets for development engineering

In addtion to the release engineering targets, the following target will build the artifact for your local
environment.   The built artifact is located in the repo top directory.  The install target will build and install
the plugin into your local cf command. The same GMake variables for release engineering are available for development
engineering.
```
gmake build
./ocf-scheduler-cf-plugin
```
or
```
gmake install
./ocf-scheduler-cf-plugin
```

Clean up the build or install target generated artifacts
```
gmake clean
```

## References

[CF Plugin API](https://github.com/cloudfoundry/cli/blob/master/plugin/plugin_examples/DOC.md) documentation

## History

* v0.0.3 - Now with Job disk/memory quotas
* v0.0.2 - Now with a version (but not aversion)
* v0.0.1 - Initial release
